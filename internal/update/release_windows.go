package update

import (
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/BeyondXinXin/Hush/internal/product"
	"golang.org/x/sys/windows"
)

const downloadBase = "https://codex.beyondxin.com:62897/downloads/"

var ErrUnpublished = errors.New("服务器尚未发布 Hush 版本")

var client = &http.Client{
	Timeout:       5 * time.Minute,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type Release struct {
	Version string `json:"version"`
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
}

type Pending struct {
	Release
	path, installed string
}

func (p *Pending) Discard() { os.Remove(p.path) }

func version(s string) []int {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return nil
	}
	var v []int
	for _, p := range parts {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil || strconv.FormatUint(n, 10) != p {
			return nil
		}
		v = append(v, int(n))
	}
	return v
}

func compare(a, b string) int { return slices.Compare(version(a), version(b)) }

func (r Release) valid() bool {
	hash, err := hex.DecodeString(r.SHA256)
	return version(r.Version) != nil && r.Size > 0 && r.Size <= 512<<20 && err == nil && len(hash) == sha256.Size
}

func fetch(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		if res.StatusCode == http.StatusNotFound && strings.HasSuffix(url, "/Hush-latest.json") {
			return nil, ErrUnpublished
		}
		return nil, fmt.Errorf("服务器返回 %s", res.Status)
	}
	return res, nil
}

// Check reads only the published version manifest.
func Check(ctx context.Context) (*Release, error) {
	return checkVersion(ctx, downloadBase, product.Version)
}

func checkVersion(ctx context.Context, base, current string) (*Release, error) {
	check, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, err := fetch(check, base+"Hush-latest.json")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	const limit = 8192
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	var r Release
	if len(data) > limit || json.Unmarshal(data, &r) != nil || !r.valid() {
		return nil, errors.New("服务器的版本清单无效")
	}
	if compare(r.Version, current) <= 0 {
		return nil, nil
	}
	return &r, nil
}

func (r Release) Download(ctx context.Context, installed string) (*Pending, error) {
	return r.download(ctx, downloadBase, installed)
}

func (r Release) download(ctx context.Context, base, installed string) (*Pending, error) {
	if !r.valid() {
		return nil, errors.New("更新清单无效")
	}
	res, err := fetch(ctx, base+"Hush-"+r.Version+"-windows-x64.exe")
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	dir := stageDir(installed)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	out, err := os.CreateTemp(dir, "release-*.exe")
	if err != nil {
		return nil, err
	}
	err = errors.Join(copyVerified(out, res.Body, r), out.Close())
	if err == nil {
		err = matchExecutable(out.Name(), r.Version)
	}
	if err != nil {
		os.Remove(out.Name())
		return nil, err
	}
	return &Pending{r, out.Name(), installed}, nil
}

func copyVerified(dst io.Writer, src io.Reader, r Release) error {
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, hash), io.LimitReader(src, r.Size+1))
	if err != nil {
		return err
	}
	if n != r.Size || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), r.SHA256) {
		return errors.New("更新文件大小或 SHA-256 校验失败")
	}
	return nil
}

func verifyFile(path string, r Release) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := copyVerified(io.Discard, f, r); err != nil {
		return err
	}
	return matchExecutable(path, r.Version)
}

func matchExecutable(path, want string) error {
	got, err := executableVersion(path)
	if err == nil && got != want {
		return fmt.Errorf("程序版本 %s 与清单 %s 不符", got, want)
	}
	return err
}

func executableVersion(path string) (string, error) {
	f, err := pe.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || f.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return "", errors.New("更新文件不是 Windows x64 应用程序")
	}
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil {
		return "", err
	}
	if size == 0 || size > 1<<20 {
		return "", errors.New("程序版本资源无效")
	}
	buf := make([]byte, size)
	block := unsafe.Pointer(&buf[0])
	if err := windows.GetFileVersionInfo(path, 0, size, block); err != nil {
		return "", err
	}
	field := func(key string) string {
		var ptr *uint16
		var n uint32
		if windows.VerQueryValue(block, `\StringFileInfo\080404b0\`+key, unsafe.Pointer(&ptr), &n) != nil || n == 0 || n > size/2 {
			return ""
		}
		return windows.UTF16ToString(unsafe.Slice(ptr, n))
	}
	v := field("ProductVersion")
	if version(v) == nil || field("MyGoIdentifier") != product.Identifier {
		return "", errors.New("更新文件的 Hush 标识或版本无效")
	}
	return v, nil
}
