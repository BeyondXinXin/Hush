package search

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/BeyondXinXin/Hush/internal/workspace"
)

type listOptions struct {
	exclude        globs
	useIgnoreFiles bool
	workspace      *workspace.Workspace
}

func listFiles(ctx context.Context, root string, o listOptions, visit func(rel string) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return walkFiles(ctx, root, ".", o, visit)
}

func validListedPath(rel string) bool {
	if rel == "." || path.Clean(rel) != rel || !filepath.IsLocal(filepath.FromSlash(rel)) || filepath.ToSlash(rel) != rel {
		return false
	}
	for component := range strings.SplitSeq(rel, "/") {
		if strings.EqualFold(component, ".git") {
			return false
		}
	}
	return true
}

type fileListing struct {
	ctx     context.Context
	files   *os.Root
	exclude globs
	ignore  *ignoreMatcher
	visit   func(string) error
}

func listingRoot(root string, ws *workspace.Workspace) (*os.Root, error) {
	if ws == nil {
		return os.OpenRoot(root)
	}
	files, _, err := ws.FileRoot(".")
	return files, err
}

func openFileListing(ctx context.Context, root string, o listOptions, visit func(string) error) (fileListing, error) {
	files, err := listingRoot(root, o.workspace)
	if err != nil {
		return fileListing{}, err
	}
	listing := fileListing{ctx: ctx, files: files, exclude: o.exclude, visit: visit}
	if o.useIgnoreFiles {
		listing.ignore = &ignoreMatcher{files: files, dirs: make(map[string]ignoreDirectory)}
	}
	return listing, nil
}

func (l fileListing) close(err *error) {
	closeErr := l.files.Close()
	if *err == nil {
		*err = closeErr
	}
}

func walkFiles(ctx context.Context, root, start string, o listOptions, visit func(rel string) error) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	if start != "." && !validListedPath(start) {
		return nil
	}
	listing, err := openFileListing(ctx, root, o, visit)
	if err != nil {
		return err
	}
	defer listing.close(&err)
	if start != "." {
		dir, err := listing.existingDir(start)
		if err != nil || !dir {
			return err
		}
	}
	return listing.walkDir(start)
}

func (l fileListing) existingDir(rel string) (bool, error) {
	var name string
	for component := range strings.SplitSeq(rel, "/") {
		name = filepath.Join(name, component)
		info, err := l.files.Lstat(name)
		if missingEntry(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !info.IsDir() {
			return false, nil
		}
	}
	return true, nil
}

func (l fileListing) walkDir(rel string) error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	if skip, err := l.skipped(rel, true); skip || err != nil {
		return err
	}
	dir, err := l.files.Open(filepath.FromSlash(rel))
	if rel != "." && missingEntry(err) {
		return nil
	}
	if err != nil {
		return err
	}
	err = l.walkChildren(rel, dir)
	closeErr := dir.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func (l fileListing) walkChildren(parent string, dir *os.File) error {
	const batchSize = 128
	for {
		entries, err := dir.ReadDir(batchSize)
		for _, entry := range entries {
			if err := l.ctx.Err(); err != nil {
				return err
			}
			if strings.EqualFold(entry.Name(), ".git") {
				continue
			}
			if err := l.visitEntry(path.Join(parent, entry.Name()), entry); err != nil {
				return err
			}
		}
		if err == io.EOF {
			return l.ctx.Err()
		}
		if err != nil {
			return err
		}
	}
}

func (l fileListing) visitEntry(rel string, entry fs.DirEntry) error {
	if entry.IsDir() {
		return l.walkDir(rel)
	}
	if entry.Type().IsRegular() && !l.exclude.matchesPath(rel, false) {
		return l.visitFile(rel)
	}
	return nil
}

func (l fileListing) visitFile(rel string) error {
	if l.ignore != nil {
		if skip, err := l.ignore.ignored(rel, false); skip || err != nil {
			return err
		}
	}
	return l.visit(rel)
}

func (l fileListing) skipped(rel string, isDir bool) (bool, error) {
	if l.exclude.matchesPath(rel, isDir) {
		return true, nil
	}
	if l.ignore != nil {
		return l.ignore.ignored(rel, isDir)
	}
	return false, nil
}
