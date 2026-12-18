package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNotDiagramAsset is returned when a file is neither a .mmd file nor a
// supported image.
var ErrNotDiagramAsset = errors.New("solo se abren diagramas .mmd o imágenes png, jpg, gif, webp o svg")

// ErrDiagramTooLarge is returned when a .mmd file exceeds maxMermaidFileBytes.
var ErrDiagramTooLarge = errors.New("el diagrama supera el tamaño máximo de 512 KB")

// maxMermaidFileBytes bounds how much of a single .mmd file is loaded.
const maxMermaidFileBytes = 512 << 10

// Sources of a diagram entry.
const (
	DiagramSourceMarkdown = "markdown" // mermaid blocks of a .md file
	DiagramSourceMermaid  = "mermaid"  // a .mmd file
	DiagramSourceImage    = "image"    // an image file
)

// States of a requirement an ADR or diagram names.
const (
	ArchReqKnown     = "known"     // defined by a board of the project
	ArchReqMissing   = "missing"   // well formed, but no board defines it
	ArchReqInvalid   = "invalid"   // not <tablero>#REQ-###
	ArchReqUnchecked = "unchecked" // the project has no boards to check against
)

// ArchLink is one end of a supersedes relation. Ref is the value as written
// (an ADR ID or a path); the rest is set only when Found.
type ArchLink struct {
	Ref    string `json:"ref"`
	ID     string `json:"id"`
	Path   string `json:"path"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Found  bool   `json:"found"`
}

// ArchRequirement is a requirement named by an ADR or diagram, checked
// against the project's boards.
type ArchRequirement struct {
	ID        string `json:"id"`
	Board     string `json:"board"`
	BoardPath string `json:"boardPath"`
	State     string `json:"state"`
}

// ArchADR is an architecture decision record (type: adr).
type ArchADR struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Date   string `json:"date"`
	Path   string `json:"path"`
	// Supersedes are the ADRs this one replaces; SupersededBy is the computed
	// inverse, plus whatever the document declares in superseded_by.
	Supersedes   []ArchLink        `json:"supersedes"`
	SupersededBy []ArchLink        `json:"supersededBy"`
	Requirements []ArchRequirement `json:"requirements"`
}

// MermaidBlock is one mermaid block of a markdown file, in document order.
// Kind is the diagram type its first statement names (flowchart, erDiagram…).
type MermaidBlock struct {
	Index int    `json:"index"`
	Kind  string `json:"kind"`
	Code  string `json:"code"`
}

// ArchDiagram is a diagram of the project: a markdown file with type: diagram
// or with mermaid blocks in an architecture folder, a .mmd file or an image
// under docs/diagrams/. Files are loaded on demand with ReadDiagramAsset.
type ArchDiagram struct {
	ID           string            `json:"id"`
	Title        string            `json:"title"`
	Status       string            `json:"status"`
	Kind         string            `json:"kind"`
	Path         string            `json:"path"`
	Source       string            `json:"source"`
	Blocks       []MermaidBlock    `json:"blocks"`
	Requirements []ArchRequirement `json:"requirements"`
}

// UnclassifiedArchDoc is a markdown file of an architecture folder without a
// type, and the frontmatter proposed for it. Block is the exact text to
// copy; the app never writes it.
type UnclassifiedArchDoc struct {
	Path  string `json:"path"`
	Type  string `json:"type"`
	ID    string `json:"id"`
	Title string `json:"title"`
	Block string `json:"block"`
}

// Architecture is the read-only index behind the Arquitectura tab (v3.4).
type Architecture struct {
	ADRs         []ArchADR             `json:"adrs"`
	Diagrams     []ArchDiagram         `json:"diagrams"`
	Problems     []TraceProblem        `json:"problems"`
	Unclassified []UnclassifiedArchDoc `json:"unclassified"`
}

// DiagramAsset is the content of a diagram file. A .mmd file comes as Text;
// an image comes as a data: URL the frontend shows in <img>, where an SVG
// cannot run scripts.
type DiagramAsset struct {
	Path    string `json:"path"`
	Source  string `json:"source"`
	Text    string `json:"text"`
	DataURL string `json:"dataUrl"`
}

var (
	adrID          = regexp.MustCompile(`^ADR-\d{3,}$`)
	diagramID      = regexp.MustCompile(`^DG-\d{3,}$`)
	archProposalID = regexp.MustCompile(`^(ADR|DG)-(\d{3,})$`)
	isoDate        = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	adrStatuses    = map[string]bool{"proposed": true, "accepted": true, "superseded": true, "deprecated": true}
	// adrDirs hold ADRs as direct children; diagramDirs hold diagrams at any
	// depth. Only diagramAssetsDir contributes .mmd and image files.
	adrDirs          = []string{"docs/adr/", "docs/adrs/"}
	diagramDirs      = []string{"docs/diagrams/", "docs/architecture/"}
	diagramAssetsDir = "docs/diagrams/"
	diagramAssetExts = map[string]string{
		".mmd": DiagramSourceMermaid, ".svg": DiagramSourceImage, ".png": DiagramSourceImage,
		".jpg": DiagramSourceImage, ".jpeg": DiagramSourceImage, ".webp": DiagramSourceImage,
	}
)

const adrStatusLabel = "proposed, accepted, superseded o deprecated"

// BuildArchitecture indexes the project's ADRs and diagrams. It lists the
// files with one git call, reads documents and boards with bounded reads and
// never writes. A document that cannot be read or does not follow the
// convention becomes a problem; it never makes the whole index fail.
func BuildArchitecture(ctx context.Context, root string) (Architecture, error) {
	files, err := listProjectFiles(ctx, root)
	if err != nil {
		return Architecture{}, err
	}
	arch := Architecture{ADRs: []ArchADR{}, Diagrams: []ArchDiagram{}, Problems: []TraceProblem{}, Unclassified: []UnclassifiedArchDoc{}}
	add := func(p, id, format string, args ...any) {
		arch.Problems = append(arch.Problems, TraceProblem{Path: p, ID: id, Message: fmt.Sprintf(format, args...)})
	}

	var (
		adrs       []adrDoc
		diagrams   []diagramDoc
		untyped    []untypedArchDoc
		usedIDs    = map[string]int{}    // ADR / DG → highest number in use
		known      = map[string]bool{}   // qualified requirement IDs
		boardPaths = map[string]string{} // board name → path
		boards     = 0
	)
	for _, rel := range files {
		if err := ctx.Err(); err != nil {
			return Architecture{}, err
		}
		if !isMarkdown(rel) {
			if source, ok := diagramAssetExts[strings.ToLower(path.Ext(rel))]; ok && underDir(rel, diagramAssetsDir) {
				kind := strings.TrimPrefix(strings.ToLower(path.Ext(rel)), ".")
				if source == DiagramSourceMermaid {
					kind = "mermaid"
				}
				arch.Diagrams = append(arch.Diagrams, ArchDiagram{Title: path.Base(rel), Kind: kind, Path: rel,
					Source: source, Blocks: []MermaidBlock{}, Requirements: []ArchRequirement{}})
			}
			continue
		}
		doc, err := ReadDoc(root, rel)
		if err != nil {
			// The error may carry an absolute path; the problem names only the
			// project-relative one.
			if isBoardPath(rel) {
				boards++
				add(rel, "", "no se pudo leer el tablero")
			} else if errors.Is(err, ErrPathOutsideProject) {
				add(rel, "", "el documento pasa por un enlace o sale del proyecto")
			} else {
				add(rel, "", "no se pudo leer el documento")
			}
			continue
		}
		if isBoardPath(rel) {
			boards++
			b := ParseBoard(rel, doc.Body)
			name := strings.TrimSuffix(path.Base(rel), path.Ext(rel))
			boardPaths[name] = rel
			if b.TraceMode != "" {
				for _, r := range b.Requirements {
					known[name+"#"+r.ID] = true
				}
			}
			continue
		}
		meta := doc.Meta
		if meta == nil {
			meta = &DocMeta{}
		}
		if m := archProposalID.FindStringSubmatch(meta.ID); m != nil {
			n, _ := strconv.Atoi(m[2])
			usedIDs[m[1]] = max(usedIDs[m[1]], n)
		}
		switch meta.Type {
		case "adr":
			adrs = append(adrs, adrDoc{path: rel, meta: *meta, title: docTitle(*meta, doc)})
		case "diagram":
			diagrams = append(diagrams, diagramDoc{path: rel, meta: *meta, title: docTitle(*meta, doc), blocks: mermaidBlocks(doc.Body)})
		default:
			inADRDir := isDirectChild(rel, adrDirs)
			inDiagramDir := underAnyDir(rel, diagramDirs)
			if !inADRDir && !inDiagramDir {
				continue
			}
			var blocks []MermaidBlock
			if inDiagramDir {
				blocks = mermaidBlocks(doc.Body)
			}
			if len(blocks) > 0 {
				diagrams = append(diagrams, diagramDoc{path: rel, meta: DocMeta{Kind: meta.Kind, Status: meta.Status},
					title: docTitle(*meta, doc), blocks: blocks, pathOnly: true})
			}
			if meta.Type != "" || excludedFromProposals(rel) {
				continue // classified as something else, or a README and the like
			}
			switch {
			case inADRDir:
				untyped = append(untyped, untypedArchDoc{doc: doc, typ: "adr"})
			case len(blocks) > 0:
				untyped = append(untyped, untypedArchDoc{doc: doc, typ: "diagram"})
			}
		}
	}

	requirement := func(p, id, req string) ArchRequirement {
		r := ArchRequirement{ID: req, State: ArchReqUnchecked}
		if !qualifiedReqID.MatchString(req) {
			r.State = ArchReqInvalid
			add(p, id, "requisito con formato inválido: %s (se espera <tablero>#REQ-###)", req)
			return r
		}
		r.Board, _, _ = strings.Cut(req, "#")
		r.BoardPath = boardPaths[r.Board]
		if boards == 0 {
			return r
		}
		if known[req] {
			r.State = ArchReqKnown
		} else {
			r.State = ArchReqMissing
			add(p, id, "requisito inexistente: %s", req)
		}
		return r
	}
	requirements := func(p, id string, reqs []string) []ArchRequirement {
		out := []ArchRequirement{}
		for _, req := range reqs {
			out = append(out, requirement(p, id, req))
		}
		return out
	}

	// ADRs: fields, then the supersedes graph. Path order makes the first of
	// two duplicates the earlier path.
	sort.SliceStable(adrs, func(i, j int) bool { return adrs[i].path < adrs[j].path })
	byID, byPath := map[string]int{}, map[string]int{}
	for i, a := range adrs {
		m := a.meta
		byPath[a.path] = i
		for _, f := range []struct{ name, value string }{{"id", m.ID}, {"title", m.Title}, {"status", m.Status}} {
			if f.value == "" {
				add(a.path, m.ID, "falta el campo %s", f.name)
			}
		}
		if m.ID != "" {
			if !adrID.MatchString(m.ID) {
				add(a.path, m.ID, "id con formato inválido: %s (se espera ADR-###)", m.ID)
			} else if first, dup := byID[m.ID]; dup {
				add(a.path, m.ID, "id %s duplicado en %s y %s", m.ID, adrs[first].path, a.path)
			} else {
				byID[m.ID] = i
			}
		}
		if m.Status != "" && !adrStatuses[m.Status] {
			add(a.path, m.ID, "status desconocido: %s (se espera %s)", m.Status, adrStatusLabel)
		}
		if m.Date != "" && !isoDate.MatchString(m.Date) {
			add(a.path, m.ID, "date con formato inválido: %s (se espera AAAA-MM-DD)", m.Date)
		}
	}
	resolve := func(from int, ref string) (int, bool) {
		if adrID.MatchString(ref) {
			i, ok := byID[ref]
			return i, ok
		}
		clean := strings.ReplaceAll(ref, `\`, "/")
		for _, candidate := range []string{path.Join(path.Dir(adrs[from].path), clean), path.Clean(clean)} {
			if i, ok := byPath[candidate]; ok {
				return i, true
			}
		}
		return 0, false
	}
	link := func(ref string, i int, found bool) ArchLink {
		if !found {
			return ArchLink{Ref: ref}
		}
		a := adrs[i]
		return ArchLink{Ref: ref, ID: a.meta.ID, Path: a.path, Title: a.title, Status: a.meta.Status, Found: true}
	}
	name := func(i int) string {
		if id := adrs[i].meta.ID; id != "" {
			return id
		}
		return adrs[i].path
	}
	replaces := make([][]int, len(adrs))   // i supersedes replaces[i]
	replacedBy := make([][]int, len(adrs)) // i is superseded by replacedBy[i]
	edge := func(newer, older int) {
		for _, j := range replaces[newer] {
			if j == older {
				return
			}
		}
		replaces[newer] = append(replaces[newer], older)
		replacedBy[older] = append(replacedBy[older], newer)
	}
	supersedes := make([][]ArchLink, len(adrs))
	missingBy := make([][]ArchLink, len(adrs))
	for i, a := range adrs {
		supersedes[i] = []ArchLink{}
		for _, ref := range a.meta.Supersedes {
			j, ok := resolve(i, ref)
			switch {
			case !ok:
				add(a.path, a.meta.ID, "supersedes apunta a un ADR inexistente: %s", ref)
			case j == i:
				add(a.path, a.meta.ID, "supersedes apunta al mismo ADR: %s", ref)
				continue
			default:
				edge(i, j)
			}
			supersedes[i] = append(supersedes[i], link(ref, j, ok))
		}
		for _, ref := range a.meta.SupersededBy {
			j, ok := resolve(i, ref)
			switch {
			case !ok:
				add(a.path, a.meta.ID, "superseded_by apunta a un ADR inexistente: %s", ref)
				missingBy[i] = append(missingBy[i], ArchLink{Ref: ref})
			case j == i:
				add(a.path, a.meta.ID, "superseded_by apunta al mismo ADR: %s", ref)
			default:
				edge(j, i)
			}
		}
	}
	for _, cycle := range supersedesCycles(replaces) {
		names := make([]string, 0, len(cycle)+1)
		for _, i := range cycle {
			names = append(names, name(i))
		}
		names = append(names, name(cycle[0]))
		for _, i := range cycle {
			add(adrs[i].path, adrs[i].meta.ID, "ciclo de reemplazos: %s", strings.Join(names, " → "))
		}
	}
	for i, a := range adrs {
		by := []ArchLink{}
		sort.Ints(replacedBy[i])
		for _, j := range replacedBy[i] {
			by = append(by, link(name(j), j, true))
			if a.meta.Status == "accepted" && adrs[j].meta.Status == "accepted" {
				add(a.path, a.meta.ID, "figura accepted pero %s, también accepted, lo reemplaza: le correspondería status superseded", name(j))
			}
		}
		by = append(by, missingBy[i]...)
		if a.meta.Status == "superseded" && len(replacedBy[i]) == 0 {
			add(a.path, a.meta.ID, "figura superseded pero ningún ADR del proyecto lo reemplaza")
		}
		arch.ADRs = append(arch.ADRs, ArchADR{ID: a.meta.ID, Title: a.title, Status: a.meta.Status, Date: a.meta.Date, Path: a.path,
			Supersedes: supersedes[i], SupersededBy: by, Requirements: requirements(a.path, a.meta.ID, a.meta.Requirements)})
	}
	sort.SliceStable(arch.ADRs, func(i, j int) bool {
		if arch.ADRs[i].ID != arch.ADRs[j].ID {
			return arch.ADRs[i].ID < arch.ADRs[j].ID
		}
		return arch.ADRs[i].Path < arch.ADRs[j].Path
	})

	// Diagrams: documents with type: diagram follow the DG-### convention;
	// the rest are listed by path only.
	sort.SliceStable(diagrams, func(i, j int) bool { return diagrams[i].path < diagrams[j].path })
	seenDG := map[string]string{}
	for _, d := range diagrams {
		m := d.meta
		kind := m.Kind
		if kind == "" && len(d.blocks) > 0 {
			kind = d.blocks[0].Kind
		}
		entry := ArchDiagram{ID: m.ID, Title: d.title, Status: m.Status, Kind: kind, Path: d.path,
			Source: DiagramSourceMarkdown, Blocks: d.blocks, Requirements: []ArchRequirement{}}
		if entry.Blocks == nil {
			entry.Blocks = []MermaidBlock{}
		}
		if !d.pathOnly {
			for _, f := range []struct{ name, value string }{{"id", m.ID}, {"title", m.Title}} {
				if f.value == "" {
					add(d.path, m.ID, "falta el campo %s", f.name)
				}
			}
			if m.ID != "" {
				if !diagramID.MatchString(m.ID) {
					add(d.path, m.ID, "id con formato inválido: %s (se espera DG-###)", m.ID)
				} else if first, dup := seenDG[m.ID]; dup {
					add(d.path, m.ID, "id %s duplicado en %s y %s", m.ID, first, d.path)
				} else {
					seenDG[m.ID] = d.path
				}
			}
			entry.Requirements = requirements(d.path, m.ID, m.Requirements)
		}
		arch.Diagrams = append(arch.Diagrams, entry)
	}
	sort.SliceStable(arch.Diagrams, func(i, j int) bool { return arch.Diagrams[i].Path < arch.Diagrams[j].Path })

	for _, u := range untyped { // already in path order
		arch.Unclassified = append(arch.Unclassified, proposeArch(u.doc, u.typ, usedIDs))
	}
	sortProblems(arch.Problems)
	return arch, nil
}

type adrDoc struct {
	path  string
	meta  DocMeta
	title string
}

type diagramDoc struct {
	path   string
	meta   DocMeta
	title  string
	blocks []MermaidBlock
	// pathOnly marks a markdown file listed for its mermaid blocks, without
	// type: diagram: it has no ID or requirements to check.
	pathOnly bool
}

type untypedArchDoc struct {
	doc Doc
	typ string
}

// listProjectFiles returns every file Git does not ignore, as slash paths
// sorted by name, leaving out .git, node_modules, vendor, folders and
// whatever is not a regular file (links included).
func listProjectFiles(ctx context.Context, root string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := gitCommand(ctx, root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return nil, fmt.Errorf("no se pudo listar los archivos con git: %w", err)
	}
	seen := map[string]bool{}
	var files []string
	for _, raw := range bytes.Split(out, []byte{0}) {
		rel := string(raw)
		if rel == "" || seen[rel] || hasExcludedSegment(rel) {
			continue
		}
		seen[rel] = true
		// Only markdown and diagram files matter; skip the Lstat for the rest.
		if _, asset := diagramAssetExts[strings.ToLower(path.Ext(rel))]; !asset && !isMarkdown(rel) {
			continue
		}
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || !info.Mode().IsRegular() {
			continue // deleted from disk but still in the index, or a link
		}
		files = append(files, rel)
	}
	sort.Strings(files)
	return files, nil
}

// underDir reports whether rel is inside dir ("docs/diagrams/"), at any
// depth, comparing folder names without case.
func underDir(rel, dir string) bool {
	return len(rel) > len(dir) && strings.EqualFold(rel[:len(dir)], dir)
}

func underAnyDir(rel string, dirs []string) bool {
	for _, dir := range dirs {
		if underDir(rel, dir) {
			return true
		}
	}
	return false
}

// isDirectChild reports whether rel is a file directly inside one of dirs.
func isDirectChild(rel string, dirs []string) bool {
	for _, dir := range dirs {
		if underDir(rel, dir) && !strings.Contains(rel[len(dir):], "/") {
			return true
		}
	}
	return false
}

// docTitle is the frontmatter title, else the first heading, else the file
// name without extension.
func docTitle(meta DocMeta, doc Doc) string {
	if meta.Title != "" {
		return meta.Title
	}
	if h := firstHeading(doc.Body); h != "" {
		return h
	}
	return strings.TrimSuffix(path.Base(doc.Path), path.Ext(doc.Path))
}

// mermaidBlocks returns the fenced ```mermaid blocks of a markdown body, in
// order. An unclosed fence runs to the end of the document.
func mermaidBlocks(body string) []MermaidBlock {
	var blocks []MermaidBlock
	var code []string
	fence, inMermaid := "", false
	flush := func() {
		text := strings.Join(code, "\n")
		blocks = append(blocks, MermaidBlock{Index: len(blocks), Kind: mermaidKind(text), Code: text})
		code = nil
	}
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				if inMermaid {
					flush()
				}
				fence, inMermaid = "", false
			} else if inMermaid {
				code = append(code, line)
			}
			continue
		}
		for _, mark := range []string{"`", "~"} {
			if !strings.HasPrefix(t, strings.Repeat(mark, 3)) {
				continue
			}
			n := len(t) - len(strings.TrimLeft(t, mark))
			fence = t[:n]
			info := strings.Fields(strings.ToLower(t[n:]))
			inMermaid = len(info) > 0 && info[0] == "mermaid"
			break
		}
	}
	if inMermaid {
		flush()
	}
	return blocks
}

// mermaidKind returns the diagram type a mermaid source starts with, skipping
// blank lines, %% comments and a leading --- config block.
func mermaidKind(code string) string {
	inConfig, started := false, false
	for _, line := range strings.Split(code, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case t == "---" && (inConfig || !started):
			inConfig, started = !inConfig, true
			continue
		case inConfig, t == "", strings.HasPrefix(t, "%%"):
			continue
		}
		kind := strings.FieldsFunc(t, func(r rune) bool { return r == ' ' || r == '\t' || r == ';' || r == ':' })
		if len(kind) == 0 {
			return ""
		}
		return kind[0]
	}
	return ""
}

// supersedesCycles returns each cycle of the supersedes graph once, as the
// node indexes along it, starting at its lowest index.
func supersedesCycles(replaces [][]int) [][]int {
	const (
		unseen = iota
		open
		done
	)
	state := make([]int, len(replaces))
	var stack []int
	var cycles [][]int
	seen := map[string]bool{}
	var visit func(i int)
	visit = func(i int) {
		state[i] = open
		stack = append(stack, i)
		for _, j := range replaces[i] {
			switch state[j] {
			case unseen:
				visit(j)
			case open:
				start := len(stack) - 1
				for stack[start] != j {
					start--
				}
				cycle := append([]int{}, stack[start:]...)
				low := 0
				for k, n := range cycle {
					if n < cycle[low] {
						low = k
					}
				}
				cycle = append(cycle[low:], cycle[:low]...)
				key := fmt.Sprint(cycle)
				if !seen[key] {
					seen[key] = true
					cycles = append(cycles, cycle)
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[i] = done
	}
	for i := range replaces {
		if state[i] == unseen {
			visit(i)
		}
	}
	return cycles
}

// proposeArch builds the frontmatter for an untyped document of an
// architecture folder: the next free ADR-### or DG-###, the first «# »
// heading or the file name as title, and the initial status of its type.
func proposeArch(doc Doc, typ string, used map[string]int) UnclassifiedArchDoc {
	prefix, status := "ADR", "proposed"
	if typ == "diagram" {
		prefix, status = "DG", "draft"
	}
	used[prefix]++
	id := fmt.Sprintf("%s-%03d", prefix, used[prefix])
	file := strings.TrimSuffix(path.Base(doc.Path), path.Ext(doc.Path))
	title := firstHeading(doc.Body)
	if title == "" {
		title = file
	}
	quoted := yamlTitle(title)
	if quoted == "" {
		title, quoted = file, yamlTitle(file)
		if quoted == "" {
			title, quoted = id, id
		}
	}
	block := fmt.Sprintf("---\ntype: %s\nid: %s\ntitle: %s\nstatus: %s\n---", typ, id, quoted, status)
	return UnclassifiedArchDoc{Path: doc.Path, Type: typ, ID: id, Title: title, Block: block}
}

// ReadDiagramAsset loads a diagram file by its project-relative path: a .mmd
// file as UTF-8 text, or an image as a data: URL. The path must stay inside
// root, without links and outside .git, node_modules and vendor. Nothing is
// written.
func ReadDiagramAsset(root, rel string) (DiagramAsset, error) {
	slash := strings.ReplaceAll(rel, `\`, "/")
	if isAbsoluteLike(slash) || isAbsoluteLike(rel) {
		return DiagramAsset{}, ErrPathOutsideProject
	}
	clean := path.Clean(slash)
	if escapes(clean) || hasExcludedSegment(clean) {
		return DiagramAsset{}, ErrPathOutsideProject
	}
	ext := strings.ToLower(path.Ext(clean))
	mime, isImage := imageTypes[ext]
	if !isImage && ext != ".mmd" {
		return DiagramAsset{}, fmt.Errorf("%s: %w", clean, ErrNotDiagramAsset)
	}
	full, err := resolveFileInside(root, clean)
	if err != nil {
		// The underlying error carries the absolute path; the frontend only
		// gets the project-relative one.
		if errors.Is(err, ErrPathOutsideProject) {
			return DiagramAsset{}, fmt.Errorf("%s pasa por un enlace o sale del proyecto: %w", clean, ErrPathOutsideProject)
		}
		return DiagramAsset{}, fmt.Errorf("no se pudo abrir %s", clean)
	}
	if throughExcludedDir(root, clean) {
		return DiagramAsset{}, fmt.Errorf("%s está en una carpeta que la app no lee: %w", clean, ErrPathOutsideProject)
	}
	if info, err := os.Lstat(full); err != nil || !info.Mode().IsRegular() {
		return DiagramAsset{}, fmt.Errorf("%s no es un archivo común", clean)
	}
	limit, tooLarge := int64(maxImageBytes), ErrImageTooLarge
	if !isImage {
		limit, tooLarge = maxMermaidFileBytes, ErrDiagramTooLarge
	}
	f, err := os.Open(full)
	if err != nil {
		return DiagramAsset{}, fmt.Errorf("no se pudo abrir %s", clean)
	}
	defer f.Close()
	// Bound the read itself, not a prior Stat: the file may grow in between.
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return DiagramAsset{}, fmt.Errorf("no se pudo leer %s", clean)
	}
	if int64(len(data)) > limit {
		return DiagramAsset{}, fmt.Errorf("%s: %w", clean, tooLarge)
	}
	if isImage {
		return DiagramAsset{Path: clean, Source: DiagramSourceImage,
			DataURL: "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)}, nil
	}
	if !utf8.Valid(data) {
		return DiagramAsset{}, fmt.Errorf("%s no es texto UTF-8", clean)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	return DiagramAsset{Path: clean, Source: DiagramSourceMermaid, Text: text}, nil
}
