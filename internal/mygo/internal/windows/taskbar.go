//go:build windows && amd64

package windows

import "unsafe"

// A window's taskbar button: progress, hiding it, flashing it, its icon.
// Explorer creates the button when the window is first shown (and again
// when Explorer restarts) and then sends TaskbarButtonCreated, so the state
// is kept on the window and applied then.

var (
	clsidTaskbarList = guid("56fdf344-fd6d-11d0-958a-006097c9a090")
	iidITaskbarList3 = guid("ea1afb91-9e28-4b86-90e9-9e9f8a5eefaf")
)

// ITaskbarList3 vtable indices and progress flags (ShObjIdl_core.h).
const (
	tbHrInit           = 3
	tbAddTab           = 4
	tbDeleteTab        = 5
	tbSetProgressValue = 9
	tbSetProgressState = 10

	tbpfNoProgress    = 0
	tbpfIndeterminate = 1
	tbpfNormal        = 2
	tbpfError         = 4
	tbpfPaused        = 8
)

// taskbar returns the shell's ITaskbarList3, created on first use, or 0.
func (b *Backend) taskbar() uintptr {
	if b.taskbarList == 0 && !b.taskbarFailed {
		var tl uintptr
		hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidTaskbarList)), 0, clsctxInprocServer,
			uintptr(unsafe.Pointer(&iidITaskbarList3)), uintptr(unsafe.Pointer(&tl)))
		if failed(hr) || tl == 0 || failed(comCall(tl, tbHrInit)) {
			b.taskbarFailed = true
			return 0
		}
		b.taskbarList = tl
	}
	return b.taskbarList
}

// applyTaskbar puts the window's state on its taskbar button.
func (w *window) applyTaskbar() {
	tl := w.b.taskbar()
	if tl == 0 {
		return
	}
	if w.skipTaskbar {
		comCall(tl, tbDeleteTab, w.hwnd)
		return
	}
	flags := map[string]uintptr{"normal": tbpfNormal, "indeterminate": tbpfIndeterminate, "paused": tbpfPaused, "error": tbpfError}[w.progress.state]
	comCall(tl, tbSetProgressState, w.hwnd, flags)
	if flags != tbpfNoProgress && flags != tbpfIndeterminate {
		const total = 10000
		comCall(tl, tbSetProgressValue, w.hwnd, uintptr(w.progress.value*total), total)
	}
}

func (w *window) SetProgressBar(state string, value float64) {
	w.progress.state, w.progress.value = state, value
	w.applyTaskbar()
}

func (w *window) SetSkipTaskbar(v bool) {
	if v == w.skipTaskbar {
		return
	}
	w.skipTaskbar = v
	if tl := w.b.taskbar(); tl != 0 && !v {
		comCall(tl, tbAddTab, w.hwnd)
	}
	w.applyTaskbar()
}

func (w *window) FlashFrame(flash bool) {
	fi := flashWInfo{HWnd: w.hwnd, Flags: flashwStop}
	if flash {
		fi.Flags = flashwAll | flashwTimerNoFG // until the window comes to the foreground
	}
	fi.Size = uint32(unsafe.Sizeof(fi))
	procFlashWindowEx.Call(uintptr(unsafe.Pointer(&fi)))
}

// SetVisibleOnAllWorkspaces does nothing: Windows offers apps no way to
// pin a window to every virtual desktop.
func (w *window) SetVisibleOnAllWorkspaces(bool) {}

// SetIcon sets the window's own icons, in the sizes of the title bar and
// the taskbar at its DPI.
func (w *window) SetIcon(png []byte) error {
	if png == nil && w.b.icon != 0 {
		w.setIcon(w.b.icon, w.b.icon)
		return nil
	}
	load := func(metric uintptr) (uintptr, error) {
		size := systemMetric(metric, w.hwnd)
		if png != nil {
			return iconFromPNG(png, int(size))
		}
		const imageIcon = 1
		h, _, err := procLoadImageW.Call(instance(), 1, imageIcon, size, size, 0)
		if h == 0 {
			return 0, err
		}
		return h, nil
	}
	const smCxSmIcon, smCxIcon = 49, 11
	small, err := load(smCxSmIcon)
	if err != nil {
		return err
	}
	big, err := load(smCxIcon)
	if err != nil {
		procDestroyIcon.Call(small)
		return err
	}
	w.setIcon(small, big)
	w.icons = [2]uintptr{small, big}
	w.resourceIcons = png == nil
	return nil
}

func (w *window) freeIcons() {
	for _, icon := range w.icons {
		if icon != 0 {
			procDestroyIcon.Call(icon)
		}
	}
	w.icons = [2]uintptr{}
}
