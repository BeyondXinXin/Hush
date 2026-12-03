// Package update manages the per-user Windows executable and its releases.
package update

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BeyondXinXin/Hush/internal/product"
	"golang.org/x/sys/windows"
)

const ApplyFlag = "--hush-apply-update"

// InstalledPath deliberately ignores HUSH_USER_DATA, which only selects preferences.
func InstalledPath() (string, error) {
	local, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(local) {
		return "", fmt.Errorf("无法确定本地应用目录 %q", local)
	}
	return filepath.Join(local, product.Publisher, product.Name, "Hush.exe"), nil
}

// Bootstrap returns the program to launch, or "" when already running there.
func Bootstrap(self, installed string) (string, error) {
	if strings.EqualFold(filepath.Clean(self), installed) {
		return "", nil
	}
	if _, err := os.Stat(installed); err == nil {
		// A directory junction can give the installed executable two path names.
		if strings.EqualFold(filepath.Base(self), filepath.Base(installed)) {
			a, e1 := os.Stat(filepath.Dir(self))
			b, e2 := os.Stat(filepath.Dir(installed))
			if e1 == nil && e2 == nil && os.SameFile(a, b) {
				return "", nil
			}
		}
		return installed, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	dir := filepath.Dir(installed)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	tmp, err := copyTemp(self, dir, "install-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	// Publish a complete file only if another first launch did not win the race.
	if err := move(tmp, installed, false); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	return installed, nil
}

func copyTemp(src, dir, pattern string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(out, in)
	if err = errors.Join(err, out.Close()); err != nil {
		os.Remove(out.Name())
		return "", err
	}
	return out.Name(), nil
}

func move(src, dest string, replace bool) error {
	from, err := windows.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	to, err := windows.UTF16PtrFromString(dest)
	if err != nil {
		return err
	}
	flags := uint32(windows.MOVEFILE_WRITE_THROUGH)
	if replace {
		flags |= windows.MOVEFILE_REPLACE_EXISTING
	}
	return windows.MoveFileEx(from, to, flags)
}

func stageDir(installed string) string { return filepath.Join(filepath.Dir(installed), "updates") }

// StartHelper runs a copy of the current version so Windows can release the
// installed image. The helper is also the previous executable for rollback.
func (p *Pending) StartHelper(relaunchArgs []string) error {
	helper, err := copyTemp(p.installed, stageDir(p.installed), "helper-*.exe")
	if err != nil {
		return err
	}
	args := []string{ApplyFlag, strconv.Itoa(os.Getpid()), filepath.Base(p.path), p.Version, p.SHA256, strconv.FormatInt(p.Size, 10)}
	err = launch(helper, append(args, relaunchArgs...)...)
	if err != nil {
		os.Remove(helper)
	}
	return err
}

func launch(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func Apply(self, installed string, args []string) error {
	dir := stageDir(installed)
	isHelper, _ := filepath.Match("helper-*.exe", filepath.Base(self))
	if !strings.EqualFold(filepath.Dir(self), dir) || !isHelper || len(args) < 5 {
		return errors.New("更新程序的启动位置或参数无效")
	}
	pid, err := strconv.ParseUint(args[0], 10, 32)
	name := args[1]
	match, _ := filepath.Match("release-*.exe", name)
	if err != nil || pid == 0 || !filepath.IsLocal(name) || filepath.Base(name) != name || !match {
		return errors.New("更新文件无效")
	}
	size, err := strconv.ParseInt(args[4], 10, 64)
	r := release{Version: args[2], SHA256: args[3], Size: size}
	if err != nil || !r.valid() || compare(r.Version, product.Version) <= 0 {
		return errors.New("更新版本无效")
	}
	path := filepath.Join(dir, name)
	defer os.Remove(path)
	// A running parent may still own the image and the single-instance lock.
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err == nil {
		result, waitErr := windows.WaitForSingleObject(h, 30000)
		windows.CloseHandle(h)
		if waitErr != nil || result != windows.WAIT_OBJECT_0 {
			return errors.New("等待 Hush 退出超时")
		}
	} else if !errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return err
	}
	return replaceAndLaunch(self, installed, path, r, args[5:])
}

func replaceAndLaunch(helper, installed, path string, r release, relaunchArgs []string) error {
	if err := verifyFile(path, r); err != nil {
		return err
	}
	current, err := executableVersion(installed)
	if err != nil {
		return err
	}
	if compare(r.Version, current) <= 0 {
		return launch(installed, relaunchArgs...)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		err = move(path, installed, true)
		if err == nil {
			break
		}
		if time.Now().After(deadline) || !(errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED)) {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := launch(installed, relaunchArgs...); err != nil {
		backup, copyErr := copyTemp(helper, filepath.Dir(installed), "rollback-*.tmp")
		if copyErr != nil {
			return errors.Join(err, copyErr)
		}
		defer os.Remove(backup)
		return errors.Join(err, move(backup, installed, true))
	}
	return nil
}

// Remove leftovers of interrupted downloads and helpers that Windows kept
// mapped until their process exited. Never touch a recent in-flight update.
func Clean(installed string) {
	dir := stageDir(installed)
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || !(strings.HasPrefix(e.Name(), "helper-") || strings.HasPrefix(e.Name(), "release-")) || filepath.Ext(e.Name()) != ".exe" {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}
