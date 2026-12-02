// Command build produces the Windows x64 editor and resets its development profile.
// Run go run ./cmd/build from the repository root.
package main

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/BeyondXinXin/Hush/internal/devprofile"
	"github.com/BeyondXinXin/Hush/internal/product"
)

func main() {
	const dir = "build"
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	out := filepath.Join(dir, product.Name+".exe")
	runGo("generate", "./cmd/hush")
	refreshIcon, err := trackExplorerIcon(out)
	if err != nil {
		log.Printf("无法读取原 EXE 的图标缓存信息：%v", err)
	}
	runGo("build", "-buildvcs=false", "-trimpath", "-ldflags=-s -w -H=windowsgui", "-o", out, "./cmd/hush")
	if refreshIcon != nil {
		refreshIcon()
	}
	if err := devprofile.Reset(); err != nil {
		log.Fatalf("编译成功，清理本地开发配置失败：%v", err)
	}
	// On Windows the Go linker can leave the previously running binary here.
	if err := os.Remove(out + "~"); err != nil && !os.IsNotExist(err) {
		log.Fatalf("无法清理上一次编译的文件：%v", err)
	}
	log.Print(out)
}

func runGo(args ...string) {
	cmd := exec.Command("go", args...)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=windows", "GOARCH=amd64")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}
