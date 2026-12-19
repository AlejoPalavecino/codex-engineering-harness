package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ErrPathOutsideProject is returned when a requested path resolves outside
// the project root (via "..", an absolute path or a symlink).
var ErrPathOutsideProject = errors.New("la ruta sale de la carpeta del proyecto")

// ErrNotMarkdown is returned when a requested document is not a .md file.
var ErrNotMarkdown = errors.New("solo se pueden abrir documentos markdown (.md)")

// maxDocBytes bounds how much of a single document is loaded.
const maxDocBytes = 5 << 20

// excludedDirs are never listed even when Git does not ignore them.
var excludedDirs = map[string]bool{".git": true, "node_modules": true, "vendor": true}

// DocEntry is one markdown file of a project, with slash-separated paths
// relative to the project root.
type DocEntry struct {
	Path string `json:"path"`
	Dir  string `json:"dir"`
	Name string `json:"name"`
}

// DocMeta holds the frontmatter fields shown as a card (see the document
// convention in docs/specs/chuli-app-v3.md §6.4).
type DocMeta struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status string `json:"status"`
	// Epic and Requirements feed the traceability graph (v3.1 REQ-001).
	Epic         string   `json:"epic,omitempty"`
	Requirements []string `json:"requirements,omitempty"`
	// Date, Supersedes, SupersededBy and Kind feed the architecture view
	// (v3.4 REQ-001). Supersedes and SupersededBy hold ADR IDs or paths.
	Date         string   `json:"date,omitempty"`
	Supersedes   []string `json:"supersedes,omitempty"`
	SupersededBy []string `json:"supersededBy,omitempty"`
	Kind         string   `json:"kind,omitempty"`
}

// Doc is a markdown document split into optional metadata and body.
type Doc struct {
	Path string   `json:"path"`
	Meta *DocMeta `json:"meta"`
	Body string   `json:"body"`
}

// ListDocs returns the project's markdown files that Git does not ignore,
// excluding .git, node_modules and vendor, sorted by path.
func ListDocs(ctx context.Context, root string) ([]DocEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	// --sparse keeps a sparse index from being expanded: expanding it needs
	// every tree, and git 2.56 crashes when a missing one cannot be fetched.
	out, err := gitCommand(ctx, root, "ls-files", "-z", "--sparse", "--cached", "--others", "--exclude-standard", "--", "*.md", "*.MD", "*.markdown").Output()
	if err != nil {
		return nil, fmt.Errorf("no se pudo listar los documentos con git: %w", err)
	}
	seen := map[string]bool{}
	var docs []DocEntry
	for _, raw := range bytes.Split(out, []byte{0}) {
		rel := string(raw)
		if rel == "" || seen[rel] || hasExcludedSegment(rel) {
			continue
		}
		if !strings.EqualFold(path.Ext(rel), ".md") {
			continue
		}
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || info.IsDir() {
			continue // deleted from disk but still in the index
		}
		seen[rel] = true
		dir := path.Dir(rel)
		if dir == "." {
			dir = ""
		}
		docs = append(docs, DocEntry{Path: rel, Dir: dir, Name: path.Base(rel)})
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Path < docs[j].Path })
	return docs, nil
}

// ReadDoc loads a markdown file by its project-relative path. It rejects
// any path that resolves outside root.
func ReadDoc(root, rel string) (Doc, error) {
	full, err := resolveInside(root, rel)
	if err != nil {
		return Doc{}, err
	}
	f, err := os.Open(full)
	if err != nil {
		return Doc{}, fmt.Errorf("no se pudo abrir %s: %w", rel, err)
	}
	defer f.Close()
	// Bound the read itself, not a prior Stat: the file may grow in between.
	data, err := io.ReadAll(io.LimitReader(f, maxDocBytes+1))
	if err != nil {
		return Doc{}, fmt.Errorf("no se pudo leer %s: %w", rel, err)
	}
	if len(data) > maxDocBytes {
		return Doc{}, fmt.Errorf("%s supera el tamaño máximo de %d MB", rel, maxDocBytes>>20)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	meta, body := splitFrontmatter(text)
	return Doc{Path: filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel))), Meta: meta, Body: body}, nil
}

func resolveInside(root, rel string) (string, error) {
	if !strings.EqualFold(filepath.Ext(rel), ".md") {
		return "", ErrNotMarkdown
	}
	return resolveFileInside(root, rel)
}

// resolveFileInside returns the native path of rel under root, refusing
// absolute paths, ".." escapes and any component that is a link.
func resolveFileInside(root, rel string) (string, error) {
	native := filepath.FromSlash(rel)
	if filepath.IsAbs(native) || filepath.VolumeName(native) != "" || strings.HasPrefix(rel, "/") {
		return "", ErrPathOutsideProject
	}
	clean := filepath.Clean(native)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", ErrPathOutsideProject
	}
	if !isDir(root) {
		return "", fmt.Errorf("la carpeta del proyecto no está disponible: %s", root)
	}
	// Walk every component with Lstat and refuse links. filepath.EvalSymlinks
	// does not resolve Windows junctions, so containment cannot rely on it;
	// refusing symlinks and reparse points (ModeIrregular) inside the project
	// is stricter and behaves the same on every OS.
	cur := root
	for _, part := range strings.Split(clean, string(filepath.Separator)) {
		cur = filepath.Join(cur, part)
		info, err := os.Lstat(cur)
		if err != nil {
			return "", fmt.Errorf("no se pudo abrir %s: %w", rel, err)
		}
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return "", fmt.Errorf("%s pasa por un enlace: %w", rel, ErrPathOutsideProject)
		}
	}
	return cur, nil
}

func hasExcludedSegment(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if excludedDirs[seg] {
			return true
		}
	}
	return false
}

// splitFrontmatter separates a leading "---" YAML block. Only the fields of
// DocMeta are read: scalars, plus requirements, supersedes and superseded_by
// as an inline ([a, b]) or block (- a) list. Anything else is ignored; there is no general YAML parser, so
// anchors, aliases and tags in untrusted content have no effect (v3.1 T1).
func splitFrontmatter(text string) (*DocMeta, string) {
	if !strings.HasPrefix(text, "---\n") {
		return nil, text
	}
	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	var block, body string
	switch {
	case end >= 0:
		block, body = rest[:end], rest[end+len("\n---\n"):]
	case strings.HasSuffix(rest, "\n---"):
		block, body = strings.TrimSuffix(rest, "\n---"), ""
	default:
		return nil, text
	}
	var meta DocMeta
	var list *[]string // block list being read under a list key, if any
	lists := map[string]*[]string{
		"requirements":  &meta.Requirements,
		"supersedes":    &meta.Supersedes,
		"superseded_by": &meta.SupersededBy,
	}
	for _, line := range strings.Split(block, "\n") {
		trimmed := strings.TrimSpace(line)
		if list != nil {
			if item, ok := strings.CutPrefix(trimmed, "-"); ok && (item == "" || item[0] == ' ' || item[0] == '\t') {
				if v := stripYAMLScalar(item); v != "" {
					*list = append(*list, v)
				}
				continue
			}
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			list = nil
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		key = strings.TrimSpace(key)
		if target, ok := lists[key]; ok {
			items, block := parseYAMLList(value)
			*target = items
			if block {
				list = target
			}
			continue
		}
		value = stripYAMLScalar(value)
		switch key {
		case "id":
			meta.ID = value
		case "type":
			meta.Type = value
		case "title":
			meta.Title = value
		case "status":
			meta.Status = value
		case "epic":
			meta.Epic = value
		case "date":
			meta.Date = value
		case "kind":
			meta.Kind = value
		}
	}
	// Without the card fields there is no card to show, as in v3.0; a document
	// without type does not enter the traceability graph either.
	if meta.ID == "" && meta.Type == "" && meta.Title == "" && meta.Status == "" {
		return nil, body
	}
	return &meta, body
}

// parseYAMLList reads the value after "key:". An empty value starts a block
// list (block is true); "[a, b]" is an inline list; any other scalar counts
// as a one-item list.
func parseYAMLList(value string) (items []string, block bool) {
	v := strings.TrimSpace(value)
	if !strings.HasPrefix(v, "\"") && !strings.HasPrefix(v, "'") {
		if i := strings.Index(" "+v, " #"); i >= 0 {
			v = strings.TrimSpace(v[:i])
		}
	}
	if v == "" {
		return nil, true
	}
	if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
		for _, part := range strings.Split(v[1:len(v)-1], ",") {
			if item := stripYAMLScalar(part); item != "" {
				items = append(items, item)
			}
		}
		return items, false
	}
	if item := stripYAMLScalar(v); item != "" {
		return []string{item}, false
	}
	return nil, false
}

// stripYAMLScalar trims a scalar value, unquoting it and dropping a trailing
// " # comment" (also after a quoted value).
func stripYAMLScalar(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') {
		if end := strings.IndexByte(v[1:], v[0]); end >= 0 {
			rest := strings.TrimSpace(v[end+2:])
			if rest == "" || strings.HasPrefix(rest, "#") {
				return v[1 : end+1]
			}
		}
	}
	if i := strings.Index(v, " #"); i >= 0 {
		v = strings.TrimSpace(v[:i])
	}
	return v
}
