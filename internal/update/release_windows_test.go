package update

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestFirstLaunchDoesNotOverwriteInstalledCopy(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "install", "Hush.exe")
	var wg sync.WaitGroup
	for i := range 8 {
		src := filepath.Join(dir, fmt.Sprintf("source-%d.exe", i))
		if err := os.WriteFile(src, []byte{byte(i)}, 0600); err != nil {
			t.Fatal(err)
		}
		wg.Go(func() {
			if dest, err := Bootstrap(src, target); err != nil || dest != target {
				t.Errorf("Bootstrap returned %q, %v", dest, err)
			}
		})
	}
	wg.Wait()
	before, err := os.ReadFile(target)
	if err != nil || len(before) != 1 {
		t.Fatalf("installed copy: %x, %v", before, err)
	}
	if _, err := Bootstrap(filepath.Join(dir, "external.exe"), target); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(target)
	if string(before) != string(after) {
		t.Fatal("existing executable replaced")
	}
	if dest, err := Bootstrap(target, target); dest != "" || err != nil {
		t.Fatal(dest, err)
	}
}

func TestReleaseChecksBeforeInstalling(t *testing.T) {
	payload := []byte("download")
	hash := fmt.Sprintf("%x", sha256.Sum256(payload))
	for _, tc := range []struct {
		version, sha string
		size         int64
		fetch, fail  bool
	}{
		{"0.0.9", hash, 8, false, false}, {"0.0.10", hash, 8, false, false},
		{"0.0.11", hash, 7, true, true}, {"0.0.11", fmt.Sprintf("%064x", 0), 8, true, true},
		{"0.0.11", hash, 8, true, true}, // correct checksum, invalid executable
		{"../bad", hash, 8, false, true}, {"0.00.11", hash, 8, false, true},
	} {
		r := Release{Version: tc.version, SHA256: tc.sha, Size: tc.size}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			switch req.URL.Path {
			case "/Hush-latest.json":
				json.NewEncoder(w).Encode(r)
			case "/Hush-0.0.11-windows-x64.exe":
				w.Write(payload)
			default:
				t.Errorf("unexpected URL %q", req.URL.Path)
				http.NotFound(w, req)
			}
		}))
		target := filepath.Join(t.TempDir(), "Hush.exe")
		ctx := context.Background()
		available, err := checkVersion(ctx, server.URL+"/", "0.0.10")
		fetched := available != nil
		var p *Pending
		if fetched {
			p, err = available.download(ctx, server.URL+"/", target)
		}
		server.Close()
		if p != nil || (err != nil) != tc.fail || fetched != tc.fetch {
			t.Fatalf("%+v: %v, %v, %v", tc, p, err, fetched)
		}
		if entries, _ := os.ReadDir(stageDir(target)); len(entries) != 0 {
			t.Fatal("unverified download retained")
		}
	}
}
