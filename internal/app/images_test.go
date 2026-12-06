package app

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var pngBytes = []byte("\x89PNG\r\n\x1a\nfake")

func writeBytes(t *testing.T, root, rel string, data []byte) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadImageResolvesRelativeToTheDocument(t *testing.T) {
	repo := t.TempDir()
	writeBytes(t, repo, "assets/brand/logo.png", pngBytes)
	writeFile(t, repo, "assets/diagrams/flow chart.svg", `<svg xmlns="http://www.w3.org/2000/svg"/>`)

	cases := []struct{ doc, src, mime string }{
		{"README.md", "assets/brand/logo.png", "image/png"},
		{"README.md", "./assets/brand/logo.png?raw=true", "image/png"},
		{"docs/guide/a.md", "../../assets/brand/logo.png#top", "image/png"},
		{"docs/a.md", "../assets/diagrams/flow%20chart.svg", "image/svg+xml"},
	}
	for _, c := range cases {
		got, err := ReadImage(repo, c.doc, c.src)
		if err != nil {
			t.Errorf("ReadImage(%q, %q) err = %v", c.doc, c.src, err)
			continue
		}
		prefix := "data:" + c.mime + ";base64,"
		if !strings.HasPrefix(got, prefix) {
			t.Errorf("ReadImage(%q, %q) = %.40q, want prefix %q", c.doc, c.src, got, prefix)
			continue
		}
		if c.mime == "image/png" {
			raw, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(got, prefix))
			if string(raw) != string(pngBytes) {
				t.Errorf("ReadImage(%q, %q) decoded bytes differ", c.doc, c.src)
			}
		}
	}
}

func TestReadImageRejectsWhatIsNotALocalImageInTheProject(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	writeBytes(t, parent, "secret.png", pngBytes)
	writeBytes(t, repo, "ok.png", pngBytes)
	writeFile(t, repo, "notes.txt", "hola")
	writeFile(t, repo, "README.md", "# hola")
	writeBytes(t, repo, ".git/x.png", pngBytes)

	outside := []string{
		"../secret.png",
		"docs/../../secret.png",
		filepath.Join(parent, "secret.png"),
		"/secret.png",
		"%2e%2e/secret.png",
	}
	for _, src := range outside {
		if _, err := ReadImage(repo, "README.md", src); !errors.Is(err, ErrPathOutsideProject) {
			t.Errorf("ReadImage(%q) err = %v, want ErrPathOutsideProject", src, err)
		}
	}
	notLocal := []string{"https://example.com/a.png", "file:///C:/a.png", "data:image/png;base64,AAAA", "//host/a.png", ""}
	for _, src := range notLocal {
		if _, err := ReadImage(repo, "README.md", src); !errors.Is(err, ErrNotLocalImage) {
			t.Errorf("ReadImage(%q) err = %v, want ErrNotLocalImage", src, err)
		}
	}
	for _, src := range []string{"notes.txt", "README.md", "ok.PNG.exe"} {
		if _, err := ReadImage(repo, "README.md", src); !errors.Is(err, ErrNotImage) {
			t.Errorf("ReadImage(%q) err = %v, want ErrNotImage", src, err)
		}
	}
	writeBytes(t, repo, "node_modules/x.png", pngBytes)
	excluded := []string{".git/x.png", "node_modules/x.png"}
	// Case-insensitive file systems (Windows, macOS) and Windows' trailing-dot
	// and 8.3 aliases reach the same folders under other names.
	if _, err := os.Stat(filepath.Join(repo, ".GIT", "x.png")); err == nil {
		excluded = append(excluded, ".GIT/x.png", "Node_Modules/x.png")
	}
	if _, err := os.Stat(filepath.Join(repo, ".git.", "x.png")); err == nil {
		excluded = append(excluded, ".git./x.png", ".git%2e/x.png")
	}
	if _, err := os.Stat(filepath.Join(repo, "GIT~1", "x.png")); err == nil {
		excluded = append(excluded, "GIT~1/x.png")
	}
	for _, src := range excluded {
		if _, err := ReadImage(repo, "README.md", src); !errors.Is(err, ErrPathOutsideProject) {
			t.Errorf("ReadImage(%q) err = %v, want ErrPathOutsideProject", src, err)
		}
	}
	t.Logf("variantes de carpetas excluidas probadas: %v", excluded)
	if _, err := ReadImage(repo, "../README.md", "ok.png"); !errors.Is(err, ErrPathOutsideProject) {
		t.Errorf("document outside the project: err = %v, want ErrPathOutsideProject", err)
	}
}

func TestReadImageRejectsOversizedImage(t *testing.T) {
	repo := t.TempDir()
	writeBytes(t, repo, "big.png", make([]byte, maxImageBytes+1))
	writeBytes(t, repo, "limit.png", make([]byte, maxImageBytes))
	if _, err := ReadImage(repo, "README.md", "big.png"); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("err = %v, want ErrImageTooLarge", err)
	}
	if _, err := ReadImage(repo, "README.md", "limit.png"); err != nil {
		t.Fatalf("image at the limit: err = %v", err)
	}
}

func TestReadImageRejectsLinksLeavingTheProject(t *testing.T) {
	parent := t.TempDir()
	repo := filepath.Join(parent, "repo")
	outside := filepath.Join(parent, "outside")
	writeBytes(t, outside, "secret.png", pngBytes)
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(repo, "out"), outside).CombinedOutput(); err != nil {
			t.Skip("mklink /J unavailable:", err, string(out))
		}
	} else if err := os.Symlink(outside, filepath.Join(repo, "out")); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadImage(repo, "README.md", "out/secret.png"); !errors.Is(err, ErrPathOutsideProject) {
		t.Fatalf("err = %v, want ErrPathOutsideProject", err)
	}
}

func TestReadImageDoesNotModifyProject(t *testing.T) {
	repo := newGitRepo(t)
	writeBytes(t, repo, "assets/a.png", pngBytes)
	writeFile(t, repo, "docs/a.md", "![a](../assets/a.png)\n")
	before := treeFingerprint(t, repo)
	if _, err := ReadImage(repo, "docs/a.md", "../assets/a.png"); err != nil {
		t.Fatal(err)
	}
	if after := treeFingerprint(t, repo); after != before {
		t.Fatal("project changed while reading an image")
	}
}
