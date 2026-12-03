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
	busy          bool
	restarting    bool
	closed        bool
	cancel        context.CancelFunc
	available     *update.Release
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

// advance performs exactly one user-selected step: check, download or restart.
func (u *editorUpdates) advance() {
	if u.busy || u.restarting || u.closed {
		return
	}
	if u.pending != nil {
		u.restarting = true
		u.quit()
		return
	}
	release := u.available
	u.busy = true
	u.status = "正在检查更新…"
	if release != nil {
		u.status = "正在下载 " + release.Version + "…"
	}
	u.refresh()
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel = cancel
	go func() {
		defer cancel()
		var pending *update.Pending
		var err error
		if release == nil {
			update.Clean(u.installed)
			release, err = update.Check(ctx)
		} else {
			pending, err = release.Download(ctx, u.installed)
		}
		mygo.RunOnMain(func() {
			if u.closed {
				return
			}
			u.busy, u.cancel = false, nil
			switch {
			case errors.Is(err, update.ErrUnpublished):
				u.status = err.Error()
			case err != nil:
				u.status = "更新失败：" + err.Error()
			case pending != nil:
				u.pending = pending
				pending = nil
				u.status = u.pending.Version + " 已就绪"
			case release != nil:
				u.available = release
				u.status = "发现新版本 " + release.Version
			default:
				u.status = "已是最新版本"
			}
			u.refresh()
		})
		if pending != nil {
			pending.Discard()
		}
	}()
}

func (u *editorUpdates) cancelRestart() {
	if u.restarting {
		u.restarting = false
		u.refresh()
	}
}
