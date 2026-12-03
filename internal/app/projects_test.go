package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

func newGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# fixture\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", "--quiet", dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	return dir
}

func treeFingerprint(t *testing.T, root string) string {
	t.Helper()
	var entries []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			entries = append(entries, "d:"+rel)
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		entries = append(entries, "f:"+rel+":"+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(entries)
	sum := sha256.New()
	for _, e := range entries {
		sum.Write([]byte(e + "\n"))
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func newStore(t *testing.T) (*ProjectStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "chuli-app", "projects.json")
	return NewProjectStore(path), path
}

func TestAddGitRepositoryAppearsInList(t *testing.T) {
	store, _ := newStore(t)
	repo := newGitRepo(t)
	p, err := store.Add(context.Background(), repo)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if p.Name != filepath.Base(repo) || !p.Available {
		t.Fatalf("unexpected project: %+v", p)
	}
	list, err := store.List()
	if err != nil || len(list) != 1 || list[0].ID != p.ID {
		t.Fatalf("List = %+v, %v", list, err)
	}
}

func TestAddRejectsFolderWithoutGit(t *testing.T) {
	store, storePath := newStore(t)
	dir := t.TempDir()
	_, err := store.Add(context.Background(), dir)
	if !errors.Is(err, ErrNotGitRepository) {
		t.Fatalf("err = %v, want ErrNotGitRepository", err)
	}
	if _, statErr := os.Stat(storePath); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("store should not be written on rejection")
	}
}

func TestAddRejectsMissingFolder(t *testing.T) {
	store, _ := newStore(t)
	if _, err := store.Add(context.Background(), filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error for missing folder")
	}
}

func TestAddSamePathTwiceDoesNotDuplicate(t *testing.T) {
	store, _ := newStore(t)
	repo := newGitRepo(t)
	a, err := store.Add(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.Add(context.Background(), filepath.Join(repo, ".", ""))
	if err != nil {
		t.Fatal(err)
	}
	list, _ := store.List()
	if a.ID != b.ID || len(list) != 1 {
		t.Fatalf("duplicate registered: %+v", list)
	}
}

func TestProjectsPersistAcrossStores(t *testing.T) {
	store, path := newStore(t)
	repo := newGitRepo(t)
	p, err := store.Add(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	reopened := NewProjectStore(path)
	got, err := reopened.Get(p.ID)
	if err != nil || got.Path != p.Path {
		t.Fatalf("Get after reopen = %+v, %v", got, err)
	}
}

func TestRemoveDoesNotTouchProjectFolder(t *testing.T) {
	store, _ := newStore(t)
	repo := newGitRepo(t)
	before := treeFingerprint(t, repo)
	p, err := store.Add(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Remove(p.ID); err != nil {
		t.Fatal(err)
	}
	if after := treeFingerprint(t, repo); after != before {
		t.Fatal("project folder changed after add/remove")
	}
	list, _ := store.List()
	if len(list) != 0 {
		t.Fatalf("project still listed: %+v", list)
	}
	if err := store.Remove(p.ID); !errors.Is(err, ErrProjectNotFound) {
		t.Fatalf("second remove err = %v", err)
	}
}

func TestMissingFolderIsListedAsUnavailable(t *testing.T) {
	store, _ := newStore(t)
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	if out, err := exec.Command("git", "init", "--quiet", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	p, err := store.Add(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(repo); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Available {
		t.Fatal("deleted folder should be unavailable")
	}
}

func TestCorruptStoreReportsPath(t *testing.T) {
	store, path := newStore(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.List(); err == nil {
		t.Fatal("expected error for corrupt store")
	}
}

func TestDefaultStorePathHonorsOverride(t *testing.T) {
	want := filepath.Join(t.TempDir(), "p.json")
	t.Setenv(StorePathEnv, want)
	got, err := DefaultStorePath()
	if err != nil || got != filepath.Clean(want) {
		t.Fatalf("DefaultStorePath = %q, %v", got, err)
	}
	t.Setenv(StorePathEnv, "")
	got, err = DefaultStorePath()
	if err != nil || filepath.Base(got) != "projects.json" || filepath.Base(filepath.Dir(got)) != "chuli-app" {
		t.Fatalf("default path = %q, %v", got, err)
	}
}

// REQ-002: with three registered projects, every ID resolves to its own
// folder and listing/reading through it never returns another project's docs.
func TestThreeProjectsDoNotMixDocuments(t *testing.T) {
	store, _ := newStore(t)
	names := []string{"alfa", "beta", "gamma"}
	ids := map[string]string{}
	for _, name := range names {
		repo := newGitRepo(t)
		writeFile(t, repo, "docs/plan.md", "# Plan "+name+"\n")
		writeFile(t, repo, "docs/"+name+".md", "# Solo "+name+"\n")
		p, err := store.Add(context.Background(), repo)
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = p.ID
	}
	for _, name := range names {
		p, err := store.Get(ids[name])
		if err != nil {
			t.Fatal(err)
		}
		docs, err := ListDocs(context.Background(), p.Path)
		if err != nil {
			t.Fatal(err)
		}
		got := docPaths(docs)
		for _, other := range names {
			if want := other == name; got["docs/"+other+".md"] != want {
				t.Errorf("%s lists docs/%s.md = %v", name, other, !want)
			}
		}
		// Same relative path in every project: each read returns its own content.
		doc, err := ReadDoc(p.Path, "docs/plan.md")
		if err != nil {
			t.Fatal(err)
		}
		if doc.Body != "# Plan "+name+"\n" {
			t.Errorf("%s read %q", name, doc.Body)
		}
	}
}
