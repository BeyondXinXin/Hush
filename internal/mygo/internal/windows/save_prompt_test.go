//go:build windows && amd64

package windows

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"github.com/BeyondXinXin/Hush/internal/mygo/internal/platform"
)

// Exercise the real task dialog's modal loop without interrupting the user's desktop.
func TestNativeSavePrompt(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	thread, _, _ := procGetCurrentThreadId.Call()
	old, _, _ := user32.NewProc("GetThreadDesktop").Call(thread)
	name := fmt.Sprintf("HushSavePrompt-%d", os.Getpid())
	desk, _, err := user32.NewProc("CreateDesktopW").Call(uintptr(unsafe.Pointer(u16(name))), 0, 0, 0, 0x1ff, 0)
	if desk == 0 {
		t.Skipf("private desktop unavailable: %v", err)
	}
	defer user32.NewProc("CloseDesktop").Call(desk)
	setDesktop := user32.NewProc("SetThreadDesktop")
	if ok, _, err := setDesktop.Call(desk); ok == 0 {
		t.Skipf("cannot select private desktop: %v", err)
	}
	defer setDesktop.Call(old)
	activateCommonControls()
	for _, tc := range []struct {
		action string
		want   int
	}{{"enter", 0}, {"discard", 1}, {"escape", 2}, {"close", 2}, {"save mnemonic", 0}, {"conflict", 2}, {"disabled save mnemonic", 2}} {
		opts := &platform.MessageBoxOptions{
			Title: "Hush", Type: "warning", Message: "是否要保存对 go.mod 的更改？",
			Detail: "如果不保存，你的更改将丢失。", Buttons: []string{"保存(&S)", "不保存(&N)", "取消"}, CancelID: 2,
		}
		if tc.action == "conflict" || tc.action == "disabled save mnemonic" {
			opts.DisabledIDs, opts.DefaultID = []int{0}, 2
		}
		callback := syscall.NewCallback(func(_ uintptr, _ uint32, timer, _ uintptr) uintptr {
			hwnd, _, _ := user32.NewProc("GetActiveWindow").Call()
			focus, _, _ := procGetFocus.Call()
			if hwnd == 0 || focus == 0 {
				return 0 // The modal window is still being initialized.
			}
			procKillTimer.Call(0, timer)
			if taskDialogProc == 0 {
				t.Error("expected TaskDialogIndirect")
				procPostMessageW.Call(hwnd, wmClose, 0, 0)
				return 0
			}
			switch tc.action {
			case "save mnemonic", "disabled save mnemonic":
				procPostMessageW.Call(focus, 0x0106, 's', 1<<29) // WM_SYSCHAR for Alt+S
				// If Save is disabled the dialog stays open until Escape.
				procPostMessageW.Call(focus, wmKeyDown, 0x1b, 0)
			case "discard":
				procSendMessageW.Call(hwnd, 0x400+102, firstButtonID+1, 0) // TDM_CLICK_BUTTON
			case "close":
				procPostMessageW.Call(hwnd, wmClose, 0, 0)
			case "escape":
				procPostMessageW.Call(focus, wmKeyDown, 0x1b, 0)
			default:
				procPostMessageW.Call(focus, wmKeyDown, 0x0d, 0)
			}
			return 0
		})
		timer, _, err := procSetTimer.Call(0, 0, 50, callback)
		if timer == 0 {
			t.Fatalf("set timer: %v", err)
		}
		result := (&Backend{}).messageBox(0, opts)
		procKillTimer.Call(0, timer)
		if result.Response != tc.want {
			t.Fatalf("%s returned %d, want %d", tc.action, result.Response, tc.want)
		}
	}
}
