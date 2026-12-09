package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

const (
	// watchDebounce waits for writes to settle (decision T3 in the v3.0 spec).
	watchDebounce = 300 * time.Millisecond
	// watchMaxDelay flushes even while writes keep coming, so a document that
	// is rewritten continuously still refreshes within REQ-005's 2 seconds.
	watchMaxDelay = time.Second
	// maxWatchedDirs bounds the OS watches a single project may take.
	maxWatchedDirs = 4000
)

// ErrTooManyFolders is returned when a project has more folders than the
// watcher is willing to observe; the app then works without live updates.
var ErrTooManyFolders = errors.New("el proyecto tiene demasiadas carpetas para observar cambios")

// WatchDocs reports changes to markdown files under root. onChange receives
// the slash-separated, project-relative paths that changed (modified,
// created, renamed or deleted), coalesced and sorted. Folders in
// excludedDirs and links are not followed. stop is idempotent.
func WatchDocs(ctx context.Context, root string, onChange func(paths []string)) (stop func() error, err error) {
	if !isDir(root) {
		return nil, fmt.Errorf("la carpeta del proyecto no está disponible: %s", root)
	}
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("no se pudo observar la carpeta: %w", err)
	}
	w := &docsWatcher{root: root, fw: fw, onChange: onChange, pending: map[string]bool{}, watched: map[string]bool{}}
	if err := w.addTree(root); err != nil {
		fw.Close()
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		w.loop(ctx)
	}()
	var once sync.Once
	var closeErr error
	return func() error {
		once.Do(func() {
			cancel()
			closeErr = fw.Close()
			<-done
		})
		return closeErr
	}, nil
}

type docsWatcher struct {
	root     string
	fw       *fsnotify.Watcher
	onChange func([]string)
	pending  map[string]bool
	first    time.Time
	watched  map[string]bool
}

// addTree watches dir and every plain subfolder that is not excluded.
func (w *docsWatcher) addTree(dir string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir {
				return err
			}
			return nil // a folder vanished or is unreadable: skip it
		}
		if !d.IsDir() || d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return nil
		}
		if p != w.root && excludedDirs[d.Name()] {
			return fs.SkipDir
		}
		if w.watched[p] {
			return nil
		}
		if len(w.watched) >= maxWatchedDirs {
			return ErrTooManyFolders
		}
		if err := w.fw.Add(p); err != nil {
			if p == dir {
				return fmt.Errorf("no se pudo observar %s: %w", p, err)
			}
			return nil
		}
		w.watched[p] = true
		return nil
	})
}

func (w *docsWatcher) loop(ctx context.Context) {
	var timer <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-w.fw.Events:
			if !ok {
				return
			}
			if w.handle(ev) {
				if len(w.pending) == 1 {
					w.first = time.Now()
				}
				wait := watchDebounce
				if left := watchMaxDelay - time.Since(w.first); left < wait {
					wait = max(left, 0)
				}
				timer = time.After(wait)
			}
		case _, ok := <-w.fw.Errors:
			if !ok {
				return
			}
			// Overflow or a transient error: keep watching; the next event refreshes.
		case <-timer:
			timer = nil
			w.flush()
		}
	}
}

// handle records a relevant event and reports whether it was one.
func (w *docsWatcher) handle(ev fsnotify.Event) bool {
	rel, err := filepath.Rel(w.root, ev.Name)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return false
	}
	rel = filepath.ToSlash(rel)
	if hasExcludedSegment(rel) {
		return false
	}
	if ev.Has(fsnotify.Create) {
		if info, err := os.Lstat(ev.Name); err == nil && info.IsDir() {
			// New folder: watch it and report the markdown already inside
			// (files can land before the watch is in place).
			_ = w.addTree(ev.Name)
			_ = filepath.WalkDir(ev.Name, func(p string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					if r, err := filepath.Rel(w.root, p); err == nil && watchedFile(filepath.ToSlash(r)) {
						w.pending[filepath.ToSlash(r)] = true
					}
				}
				return nil
			})
			return len(w.pending) > 0
		}
	}
	if ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename) {
		delete(w.watched, ev.Name) // harmless if it was a file
	}
	if !watchedFile(rel) {
		return false
	}
	if ev.Op == fsnotify.Chmod {
		return false
	}
	w.pending[rel] = true
	return true
}

func (w *docsWatcher) flush() {
	if len(w.pending) == 0 {
		return
	}
	paths := make([]string, 0, len(w.pending))
	for p := range w.pending {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	w.pending = map[string]bool{}
	w.onChange(paths)
}

// watchedFile reports the files whose changes are emitted: documents and
// the environments file (v3.1 Corte 2 REQ-007).
func watchedFile(rel string) bool {
	return isMarkdown(rel) || rel == environmentsFile
}

func isMarkdown(p string) bool {
	return strings.EqualFold(path.Ext(filepath.ToSlash(p)), ".md")
}
