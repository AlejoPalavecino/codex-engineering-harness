package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"
)

// REQ-005 asks for changes to show up in under 2 seconds.
const watchDeadline = 2 * time.Second

type changeLog struct {
	mu    sync.Mutex
	calls [][]string
	ch    chan []string
}

func newChangeLog() *changeLog { return &changeLog{ch: make(chan []string, 64)} }

func (c *changeLog) record(paths []string) {
	c.mu.Lock()
	c.calls = append(c.calls, paths)
	c.mu.Unlock()
	c.ch <- paths
}

// waitFor returns the first batch containing want, failing after the deadline.
func (c *changeLog) waitFor(t *testing.T, want string) []string {
	t.Helper()
	timeout := time.After(watchDeadline)
	for {
		select {
		case paths := <-c.ch:
			for _, p := range paths {
				if p == want {
					return paths
				}
			}
		case <-timeout:
			t.Fatalf("no change reported for %s within %s", want, watchDeadline)
		}
	}
}

// quiet fails if any batch arrives within d.
func (c *changeLog) quiet(t *testing.T, d time.Duration) {
	t.Helper()
	select {
	case paths := <-c.ch:
		t.Fatalf("unexpected change %v", paths)
	case <-time.After(d):
	}
}

func startWatch(t *testing.T, root string) *changeLog {
	t.Helper()
	log := newChangeLog()
	stop, err := WatchDocs(context.Background(), root, log.record)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stop() })
	return log
}

func TestWatchReportsModifiedCreatedAndDeletedDocs(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "README.md", "# uno\n")
	writeFile(t, root, "docs/a.md", "# a\n")
	log := startWatch(t, root)

	writeFile(t, root, "README.md", "# dos\n")
	log.waitFor(t, "README.md")

	writeFile(t, root, "docs/nuevo.md", "# nuevo\n")
	log.waitFor(t, "docs/nuevo.md")

	if err := os.Remove(filepath.Join(root, "docs", "a.md")); err != nil {
		t.Fatal(err)
	}
	log.waitFor(t, "docs/a.md")
}

func TestWatchFollowsNewFolders(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "README.md", "# uno\n")
	log := startWatch(t, root)

	if err := os.MkdirAll(filepath.Join(root, "docs", "adr"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Give the watcher a moment to register the new folders, then write inside.
	time.Sleep(200 * time.Millisecond)
	writeFile(t, root, "docs/adr/0001.md", "# ADR\n")
	log.waitFor(t, "docs/adr/0001.md")
}

func TestWatchIgnoresNonMarkdownAndExcludedFolders(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "README.md", "# uno\n")
	writeFile(t, root, "node_modules/pkg/README.md", "# dep\n")
	log := startWatch(t, root)

	writeFile(t, root, "main.go", "package main\n")
	writeFile(t, root, "node_modules/pkg/README.md", "# dep 2\n")
	writeFile(t, root, ".git/HEAD", "ref: refs/heads/main\n")
	log.quiet(t, time.Second)
}

func TestWatchCoalescesBurstsOfWrites(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "README.md", "# uno\n")
	log := startWatch(t, root)

	for i := 0; i < 10; i++ {
		writeFile(t, root, "README.md", "# versión\n")
		time.Sleep(20 * time.Millisecond)
	}
	got := log.waitFor(t, "README.md")
	if !reflect.DeepEqual(got, []string{"README.md"}) {
		t.Fatalf("batch = %v", got)
	}
	log.quiet(t, 600*time.Millisecond)
}

func TestWatchReportsEveryPathOfABatchOnce(t *testing.T) {
	root := t.TempDir()
	log := startWatch(t, root)

	writeFile(t, root, "b.md", "b\n")
	writeFile(t, root, "a.md", "a\n")
	writeFile(t, root, "a.md", "a2\n")
	var seen []string
	timeout := time.After(watchDeadline)
	for len(seen) < 2 {
		select {
		case paths := <-log.ch:
			seen = append(seen, paths...)
		case <-timeout:
			t.Fatalf("seen %v", seen)
		}
	}
	sort.Strings(seen)
	if !reflect.DeepEqual(seen, []string{"a.md", "b.md"}) {
		t.Fatalf("seen = %v", seen)
	}
}

func TestWatchStopsReporting(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "README.md", "# uno\n")
	log := newChangeLog()
	stop, err := WatchDocs(context.Background(), root, log.record)
	if err != nil {
		t.Fatal(err)
	}
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "README.md", "# dos\n")
	log.quiet(t, time.Second)
	if err := stop(); err != nil {
		t.Fatalf("second stop: %v", err)
	}
}

func TestWatchRejectsMissingFolder(t *testing.T) {
	if _, err := WatchDocs(context.Background(), filepath.Join(t.TempDir(), "nope"), func([]string) {}); err == nil {
		t.Fatal("expected error for a missing folder")
	}
}

// v3.1 Corte 2 REQ-007: the environments file is reported like a document,
// also when its folder is created after the watch starts; other files in
// that folder are not.
func TestWatchReportsTheEnvironmentsFile(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "README.md", "# uno\n")
	log := startWatch(t, root)

	if err := os.MkdirAll(filepath.Join(root, ".chuli"), 0o755); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	writeFile(t, root, ".chuli/notas.json", "{}\n")
	writeFile(t, root, environmentsFile, "{}\n")
	if got := log.waitFor(t, environmentsFile); slices.Contains(got, ".chuli/notas.json") {
		t.Errorf("cambios = %v", got)
	}
	writeFile(t, root, environmentsFile, `{"version": 1}`+"\n")
	log.waitFor(t, environmentsFile)
	writeFile(t, root, ".chuli/notas.json", "{\"a\": 1}\n")
	log.quiet(t, time.Second)
}
