package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/mygo"

	"github.com/BeyondXinXin/Hush/internal/app"
	"github.com/BeyondXinXin/Hush/internal/cli"
	"github.com/BeyondXinXin/Hush/internal/fonts"
	"github.com/BeyondXinXin/Hush/internal/product"
	"github.com/BeyondXinXin/Hush/internal/recovery"
	"github.com/BeyondXinXin/Hush/internal/update"
	"github.com/BeyondXinXin/Hush/internal/workspace"
	"golang.org/x/sys/windows"
)

//go:generate go run ../winres

func main() {
	args := os.Args[1:]
	wd, _ := os.Getwd()
	self, err := os.Executable()
	if err != nil {
		startupFailure(err)
	}
	installed, err := update.InstalledPath()
	if err != nil {
		startupFailure(err)
	}
	if len(args) > 0 && args[0] == update.ApplyFlag {
		if err := update.Apply(self, installed, args[1:]); err != nil {
			startupFailure(fmt.Errorf("安装更新失败：%w", err))
		}
		return
	}
	target, err := update.Bootstrap(self, installed)
	if err != nil {
		startupFailure(err)
	}
	if target != "" {
		cmd := exec.Command(target, args...)
		if cliOnly(args, wd) {
			// Forward informational commands and their exit status to the terminal.
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			if err := cmd.Run(); err != nil {
				var exit *exec.ExitError
				if errors.As(err, &exit) {
					os.Exit(exit.ExitCode())
				}
				startupFailure(err)
			}
		} else if err := cmd.Start(); err != nil {
			startupFailure(err)
		} else {
			cmd.Process.Release()
		}
		return
	}
	mygo.App.SetName(product.Name)
	mygo.App.SetVersion(product.Version)
	req, err := cli.Parse(args, wd)
	if err != nil {
		os.Exit(cliExit(err))
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	if err := fonts.Register(); err != nil {
		log.Fatal(err)
	}
	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	a := app.NewApp(launchOptions(dataDir))
	a.EnableUpdates(installed, args, showStartupError)
	mygo.App.OnSecondInstance(func(args []string, wd string) {
		req, err := cli.Parse(args, wd)
		if err != nil {
			log.Printf("hush: second instance: %v", err)
			return
		}
		a.Open(req)
	})
	mygo.App.WhenReady(func() { a.Start(req) })
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func showStartupError(err error) {
	fmt.Fprintln(os.Stderr, err)
	message, _ := windows.UTF16PtrFromString(err.Error())
	title, _ := windows.UTF16PtrFromString(product.Name)
	windows.MessageBox(0, message, title, windows.MB_ICONERROR|windows.MB_OK)
}

func startupFailure(err error) {
	wd, _ := os.Getwd()
	if cliOnly(os.Args[1:], wd) && os.Args[1] != update.ApplyFlag {
		fmt.Fprintln(os.Stderr, err)
	} else {
		showStartupError(err)
	}
	os.Exit(1)
}

func cliOnly(args []string, wd string) bool {
	if !slices.ContainsFunc(args, func(arg string) bool { return arg == "" || strings.HasPrefix(arg, "-") }) {
		return false
	}
	_, err := cli.Parse(args, wd)
	return err != nil
}

func cliExit(err error) int {
	var usage *cli.UsageError
	switch {
	case errors.Is(err, cli.ErrHelp):
		fmt.Print(cli.Usage("hush"))
		return 0
	case errors.Is(err, cli.ErrVersion):
		fmt.Println(product.Version)
		return 0
	case errors.As(err, &usage):
		fmt.Fprintln(os.Stderr, err)
		fmt.Fprint(os.Stderr, cli.Usage("hush"))
		return 2
	default:
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
}

func launchOptions(dataDir string) app.Options {
	var quarantine recovery.QuarantineFunc
	if recovery.Enabled {
		quarantine = recovery.Quarantine
	}
	open := os.Getenv("HUSH_OPEN")
	devTools := mygo.DevToolsDisabled
	if os.Getenv("HUSH_DEVTOOLS") != "" {
		devTools = mygo.DevToolsEnabled
	}
	return app.Options{
		UserData:   dataDir,
		StateDir:   stateDir(dataDir),
		HomeDir:    homeDir(),
		Environ:    os.Environ,
		Trasher:    trasher{},
		Quarantine: quarantine,
		Watcher:    watchFiles,
		AppVersion: product.Version,
		Open:       open,
		DevTools:   devTools,
	}
}

// stateDir is the directory of workspace state and recent folders.
func stateDir(userData string) string {
	if userData == "" {
		return ""
	}
	return filepath.Join(userData, "state")
}

// homeDir returns the user's home directory for terminal working directories
// and tilde path formatting.
func homeDir() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return dir
}

// trasher moves the workspace's entries to the system's trash.
type trasher struct{}

func (trasher) Trash(path string) error { return mygo.Shell.TrashItem(path) }

// watchFiles watches a directory of the workspace with MyGo's file
// watches.
func watchFiles(ctx context.Context, dir string, o workspace.WatchOptions) (workspace.Watcher, error) {
	fw, err := mygo.WatchFiles(ctx, dir, mygo.FileWatchOptions{Recursive: o.Recursive, Ignore: o.Ignore})
	if err != nil {
		return nil, watchError(err)
	}
	return fileWatcher{fw}, nil
}

type fileWatcher struct{ fw *mygo.FileWatcher }

func (w fileWatcher) Next(ctx context.Context) ([]workspace.WatchEvent, error) {
	events, err := w.fw.Next(ctx)
	if err != nil {
		return nil, watchError(err)
	}
	out := make([]workspace.WatchEvent, 0, len(events))
	for _, ev := range events {
		op, ok := watchOps[ev.Op]
		if !ok {
			continue
		}
		out = append(out, workspace.WatchEvent{Op: op, Path: ev.Path, OldPath: ev.OldPath, IsDir: ev.IsDir})
	}
	return out, nil
}

func (w fileWatcher) Close() error { return w.fw.Close() }

// watchOps are the workspace's operations of MyGo's file events.
var watchOps = map[mygo.FileOp]workspace.ChangeOp{
	mygo.FileCreate: workspace.Created,
	mygo.FileWrite:  workspace.Modified,
	mygo.FileRemove: workspace.Removed,
	mygo.FileRename: workspace.Renamed,
	mygo.FileHint:   workspace.Hint,
}

// watchError is the workspace's error of a watch's: ErrWatchLimit as the
// workspace's, which then watches the folders open in the tree.
func watchError(err error) error {
	if errors.Is(err, mygo.ErrWatchLimit) {
		return errors.Join(workspace.ErrWatchLimit, err)
	}
	return err
}
