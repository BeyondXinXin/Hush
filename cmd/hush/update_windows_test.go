package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/BeyondXinXin/Hush/internal/product"
	"github.com/BeyondXinXin/Hush/internal/update"
)

// The test executable links Hush's real Windows resources. Run copies as
// the old editor, the detached helper, and the newly installed editor.
func TestMain(m *testing.M) {
	marker := os.Getenv("HUSH_TEST_UPDATE_RESULT")
	if marker == "" {
		os.Exit(m.Run())
	}
	self, _ := os.Executable()
	installed, err := update.InstalledPath()
	switch {
	case len(os.Args) == 2 && os.Args[1] == "--test-download":
		var target *url.URL
		target, err = url.Parse(os.Getenv("HUSH_TEST_UPDATE_SERVER"))
		if err == nil {
			http.DefaultTransport = testReleaseTransport{target, http.DefaultTransport}
			var p *update.Pending
			var release *update.Release
			release, err = update.Check(context.Background())
			if err == nil && release != nil {
				p, err = release.Download(context.Background(), installed)
			}
			if err == nil && p != nil {
				err = p.StartHelper([]string{"--goto", "file with spaces.go:8:2"})
			} else if err == nil {
				err = fmt.Errorf("expected a newer release")
			}
		}
	case len(os.Args) > 1 && os.Args[1] == update.ApplyFlag:
		err = update.Apply(self, installed, os.Args[2:])
	default:
		if len(os.Args) != 3 || os.Args[1] != "--goto" || os.Args[2] != "file with spaces.go:8:2" {
			err = fmt.Errorf("lost launch arguments: %q", os.Args[1:])
		} else {
			err = os.WriteFile(marker, []byte(self), 0600)
		}
	}
	if err != nil {
		os.WriteFile(marker, []byte(err.Error()), 0600)
		os.Exit(1)
	}
}

type testReleaseTransport struct {
	target   *url.URL
	upstream http.RoundTripper
}

func (tr testReleaseTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.URL.Scheme, req.URL.Host, req.Host = tr.target.Scheme, tr.target.Host, tr.target.Host
	return tr.upstream.RoundTrip(req)
}

func resourceText(s string) []byte {
	var buf []byte
	for _, r := range utf16.Encode([]rune(s + "\x00")) {
		buf = append(buf, byte(r), byte(r>>8))
	}
	return buf
}

func TestUpdateReplacesInstalledWindowsImageAndRelaunches(t *testing.T) {
	self, _ := os.Executable()
	old, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(product.Version, ".")
	// Use a resource string of the same length to keep PE offsets intact.
	// Increase the first component with room for another digit in place.
	newVersion := ""
	for i, s := range parts {
		n, _ := strconv.Atoi(s)
		v := strconv.Itoa(n + 1)
		if len(v) == len(s) && n < 65535 {
			parts[i] = v
			newVersion = strings.Join(parts, ".")
			break
		}
	}
	if newVersion == "" {
		t.Skip("no newer same-width fixture version")
	}
	payload := bytes.ReplaceAll(old, resourceText(product.Version), resourceText(newVersion))
	if bytes.Equal(old, payload) {
		t.Fatal("regenerate the Windows version resource")
	}
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/downloads/Hush-latest.json":
			json.NewEncoder(w).Encode(map[string]any{"version": newVersion, "sha256": hash, "size": len(payload)})
		case "/downloads/Hush-" + newVersion + "-windows-x64.exe":
			w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	marker := filepath.Join(local, "launched")
	t.Setenv("HUSH_TEST_UPDATE_RESULT", marker)
	t.Setenv("HUSH_TEST_UPDATE_SERVER", server.URL)
	installed, err := update.InstalledPath()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := update.Bootstrap(self, installed); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command(installed, "--test-download").Run(); err != nil {
		result, _ := os.ReadFile(marker)
		t.Fatalf("download: %v, %s", err, result)
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		result, _ := os.ReadFile(marker)
		if len(result) > 0 {
			if !strings.EqualFold(string(result), installed) {
				t.Fatalf("helper result: %s", result)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("updated program did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	actual, err := os.ReadFile(installed)
	if err != nil || !bytes.Equal(actual, payload) {
		t.Fatal("installed EXE differs from verified download", err)
	}
}
