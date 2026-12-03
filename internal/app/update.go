package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/BeyondXinXin/Hush/internal/mygo"
	"github.com/BeyondXinXin/Hush/internal/update"
)

// One update operation is shared by every window. Its UI state lives on
// the main thread; only network and staging work runs in the background.
type editorUpdates struct {
	installed     string
	status        string
	started       bool
	automatic     bool
	busy          bool
	manual        bool
	restarting    bool
	closed        bool
	cancel        context.CancelFunc
	pending       *update.Pending
	refresh, quit func()
}

func (a *App) EnableUpdates(installed string, relaunchArgs []string, report func(error)) {
	u := &editorUpdates{installed: installed, quit: a.requestQuit, refresh: func() {
		for _, w := range a.windows {
			w.win.Invalidate()
		}
	}}
	a.opts.updates = u
	go update.Clean(installed)
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if e.SessionEnding {
			u.restarting = false
		}
	})
	mygo.App.OnQuitCanceled(func() {
		if a.quitting == nil {
			u.cancelRestart()
		}
	})
	mygo.App.OnQuit(func() {
		u.closed = true
		if u.cancel != nil {
			u.cancel()
		}
		if u.pending != nil {
			if u.restarting {
				err := u.pending.StartHelper(relaunchArgs)
				if err == nil {
					return
				}
				report(fmt.Errorf("无法启动更新程序：%w", err))
			}
			u.pending.Discard()
		}
	})
}

func (u *editorUpdates) setAutomatic(on bool) {
	u.automatic = on
	if on {
		u.check(false)
	}
}

func (u *editorUpdates) check(manual bool) {
	u.manual = u.manual || manual
	if u.busy || u.restarting || u.closed {
		return
	}
	if u.pending != nil {
		u.restart()
		return
	}
	u.busy = true
	u.status = "正在检查更新…"
	u.refresh()
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel = cancel
	go func() {
		defer cancel()
		pending, err := update.Prepare(ctx, u.installed, func(v string) {
			mygo.RunOnMain(func() {
				u.status = "正在下载 " + v + "…"
				u.refresh()
			})
		})
		mygo.RunOnMain(func() {
			if u.closed {
				return
			}
			u.busy, u.cancel = false, nil
			install := u.automatic || u.manual
			u.manual = false
			switch {
			case errors.Is(err, update.ErrUnpublished):
				u.status = err.Error()
			case err != nil:
				u.status = "更新失败：" + err.Error()
			case pending == nil:
				u.status = "已是最新版本"
			default:
				u.pending = pending
				pending = nil // ownership transferred to the UI
				u.status = u.pending.Version + " 已就绪"
				if install {
					u.restart()
				}
			}
			u.refresh()
		})
		if pending != nil {
			pending.Discard()
		}
	}()
}

func (u *editorUpdates) restart() {
	u.restarting = true
	u.quit()
}

func (u *editorUpdates) cancelRestart() {
	if u.restarting {
		u.restarting = false
		u.refresh()
	}
}
