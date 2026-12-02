package search

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListingUsesOnlyFolderRules(t *testing.T) {
	root := t.TempDir()
	writeListingFile(t, root, ".git/config", "metadata")
	writeListingFile(t, root, ".gitignore", "shown.txt")
	writeListingFile(t, root, ".ignore", "hidden.txt")
	writeListingFile(t, root, "hidden.txt", "ignore rule")
	writeListingFile(t, root, "shown.txt", "text")
	checkListing(t, root, listOptions{useIgnoreFiles: true}, ".ignore", ".gitignore", "shown.txt")
}

func TestListingSubtree(t *testing.T) {
	root := t.TempDir()
	writeListingFile(t, root, ".ignore", "/area/hidden.txt\n/elsewhere/\n")
	writeListingFile(t, root, "top.txt", "top")
	writeListingFile(t, root, "area/hidden.txt", "ignored")
	writeListingFile(t, root, "area/visible.txt", "visible")
	writeListingFile(t, root, "area/cache/intermediate.txt", "excluded")
	writeListingFile(t, root, "elsewhere/unseen.txt", "ignored")
	exclude, err := compileGlobs([]string{"area/cache"})
	if err != nil {
		t.Fatal(err)
	}
	o := listOptions{useIgnoreFiles: true, exclude: exclude}
	var got []string
	visit := func(rel string) error {
		got = append(got, rel)
		return nil
	}
	for _, start := range []string{"area", "area/cache", "elsewhere", "../outside", "missing"} {
		if err := walkFiles(t.Context(), root, start, o, visit); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"area/visible.txt"}; !slices.Equal(got, want) {
		t.Fatalf("visited %q, want %q", got, want)
	}
}

func TestListingSymlinks(t *testing.T) {
	root := t.TempDir()
	writeListingFile(t, root, "keep.txt", "content")

	outside := t.TempDir()
	writeListingFile(t, outside, "content.txt", "outside")
	if err := os.Symlink(outside, filepath.Join(root, "alias")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(root, "keep.txt"), filepath.Join(root, "file-link")); err != nil {
		t.Fatal(err)
	}
	checkListing(t, root, listOptions{}, "keep.txt")
}

func TestListingStops(t *testing.T) {
	root := t.TempDir()
	writeListingFile(t, root, "a.txt", "a")
	writeListingFile(t, root, "b.txt", "b")
	walks := map[string]func(context.Context, func(string) error) error{
		"walk": func(ctx context.Context, visit func(string) error) error {
			return walkFiles(ctx, root, ".", listOptions{}, visit)
		},
	}
	for name, walk := range walks {
		t.Run(name, func(t *testing.T) {
			want := errors.New("visitor stopped")
			n := 0
			err := walk(t.Context(), func(string) error {
				n++
				return want
			})
			if err != want || n != 1 {
				t.Fatalf("visitor error = %v after %d visits, want original error after one visit", err, n)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			n = 0
			err = walk(ctx, func(string) error {
				n++
				cancel()
				return nil
			})
			if !errors.Is(err, context.Canceled) || n != 1 {
				t.Fatalf("cancellation = %v after %d visits, want context.Canceled after one visit", err, n)
			}
		})
	}
}

func writeListingFile(t *testing.T, root, rel, body string) {
	t.Helper()
	name := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func checkListing(t *testing.T, root string, o listOptions, want ...string) {
	t.Helper()
	var got []string
	err := listFiles(t.Context(), root, o, func(rel string) error {
		got = append(got, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("listed %q, want %q", got, want)
	}
}
