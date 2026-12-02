package terminal_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeyondXinXin/Hush/internal/mygo/plugins/terminal"
)

func TestEmbeddedTerminal(t *testing.T) {
	// Windows keeps a loaded DLL mapped until process exit. Use a child so
	// the test can remove its profile, just like closing the real editor.
	if os.Getenv("HUSH_TEST_EMBEDDED_TERMINAL") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestEmbeddedTerminal$")
		cmd.Env = append(os.Environ(), "HUSH_TEST_EMBEDDED_TERMINAL=1", "HUSH_USER_DATA="+t.TempDir())
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("terminal process: %v\n%s", err, output)
		}
		return
	}
	shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	term, err := terminal.New(terminal.Options{
		Command:       []string{shell, "/D", "/Q", "/C", "echo hush-terminal-ready"},
		NoExitMessage: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	select {
	case <-term.Done():
	case <-time.After(15 * time.Second):
		t.Fatal("terminal command timed out")
	}
	if term.ExitCode() != 0 || !strings.Contains(term.Text(), "hush-terminal-ready") {
		t.Fatalf("exit %d, terminal screen %q", term.ExitCode(), term.Text())
	}
}
