// Package terminalasset materializes the embedded Windows x64 Ghostty library.
package terminalasset

import (
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/BeyondXinXin/Hush/internal/product"
	"golang.org/x/sys/windows"
)

const filename = "ghostty-vt.dll"
const digest = "53e8e2dd979702e8f2c48107af19be5a76efc2e88eb7cf1097218e899665da41"

//go:embed ghostty-vt.dll
var binary []byte

var errChecksum = errors.New("终端组件校验失败")

// Open returns a verified DLL. Keep the handle open until LoadLibrary returns
// so that Windows prevents writes or replacement between verification and use.
func Open() (*os.File, error) {
	dir, err := product.DataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	profile, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer profile.Close()
	cache := filepath.Join("cache", "terminal", digest)
	if err := profile.MkdirAll(cache, 0700); err != nil {
		return nil, err
	}
	root, err := profile.OpenRoot(cache)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	// Serialize publication across windows and processes. Closing this handle
	// releases the byte-range lock, including when a process exits mid-write.
	lock, err := root.OpenFile(".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := windows.LockFileEx(windows.Handle(lock.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, new(windows.Overlapped)); err != nil {
		return nil, err
	}
	path := filepath.Join(root.Name(), filename)
	file, err := verified(path)
	if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, errChecksum) {
		return file, err
	}
	if err := extract(root); err != nil {
		return nil, err
	}
	return verified(path)
}

func extract(root *os.Root) error {
	stage := rand.Text() + ".tmp"
	file, err := root.OpenFile(stage, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(stage)
	_, err = file.Write(binary)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return root.Rename(stage, filename)
}

func verified(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	file := os.NewFile(uintptr(handle), path)
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() != int64(len(binary)) {
		file.Close()
		return nil, errChecksum
	}
	hash := sha256.New()
	_, err = io.Copy(hash, file)
	if err != nil || hex.EncodeToString(hash.Sum(nil)) != digest {
		file.Close()
		return nil, errors.Join(errChecksum, err)
	}
	return file, nil
}
