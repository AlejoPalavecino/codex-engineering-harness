package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
)

// TraceItem is an epic or a story read from a document's frontmatter
// (v3.1 REQ-001). Fields keep whatever valid data the document has, even
// when it also has problems.
type TraceItem struct {
	ID           string   `json:"id"`
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	Status       string   `json:"status"`
	Path         string   `json:"path"`
	Epic         string   `json:"epic,omitempty"`
	Requirements []string `json:"requirements,omitempty"`
}

// TraceProblem is one reason why an element does not follow the document
// convention, with the path where it was found.
type TraceProblem struct {
	Path    string `json:"path"`
	ID      string `json:"id"`
	Message string `json:"message"`
}

// DocIndex holds the epics and stories of a project and their problems.
type DocIndex struct {
	Epics    []TraceItem    `json:"epics"`
	Stories  []TraceItem    `json:"stories"`
	Problems []TraceProblem `json:"problems"`
}

var (
	epicID          = regexp.MustCompile(`^EP-\d{3,}$`)
	storyID         = regexp.MustCompile(`^US-\d{3,}$`)
	qualifiedReqID  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*#REQ-\d{3,}$`)
	traceStatuses   = map[string]bool{"draft": true, "ready": true, "in_progress": true, "done": true, "cancelled": true}
	statusListLabel = "draft, ready, in_progress, done o cancelled"
)

// IndexDocs reads the frontmatter of every listed document and indexes its
// epics and stories. requirements is the set of qualified requirement IDs
// defined by the project's boards; nil means boards were not read, so only
// the format of a requirement is checked. A document that cannot be read or
// is invalid becomes a problem; it never makes the whole index fail.
func IndexDocs(ctx context.Context, root string, requirements map[string]bool) (DocIndex, error) {
	docs, err := ListDocs(ctx, root)
	if err != nil {
		return DocIndex{}, err
	}
	idx := DocIndex{Epics: []TraceItem{}, Stories: []TraceItem{}, Problems: []TraceProblem{}}
	for _, entry := range docs {
		doc, err := ReadDoc(root, entry.Path)
		if err != nil {
			// The error may carry an absolute path; the problem names only the
			// project-relative one.
			msg := "no se pudo leer el documento"
			if errors.Is(err, ErrPathOutsideProject) {
				msg = "el documento pasa por un enlace o sale del proyecto"
			}
			idx.Problems = append(idx.Problems, TraceProblem{Path: entry.Path, Message: msg})
			continue
		}
		if doc.Meta == nil || (doc.Meta.Type != "epic" && doc.Meta.Type != "story") {
			continue
		}
		m := doc.Meta
		item := TraceItem{ID: m.ID, Type: m.Type, Title: m.Title, Status: m.Status, Path: doc.Path}
		if m.Type == "story" {
			item.Epic, item.Requirements = m.Epic, m.Requirements
			idx.Stories = append(idx.Stories, item)
		} else {
			idx.Epics = append(idx.Epics, item)
		}
	}
	byID := func(items []TraceItem) {
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].ID != items[j].ID {
				return items[i].ID < items[j].ID
			}
			return items[i].Path < items[j].Path
		})
	}
	byID(idx.Epics)
	byID(idx.Stories)

	epics := map[string]bool{}
	for _, e := range idx.Epics {
		if epicID.MatchString(e.ID) {
			epics[e.ID] = true
		}
	}
	seen := map[string]string{} // id → first path, across epics and stories
	check := func(it TraceItem, idPattern *regexp.Regexp, idFormat string) {
		add := func(format string, args ...any) {
			idx.Problems = append(idx.Problems, TraceProblem{Path: it.Path, ID: it.ID, Message: fmt.Sprintf(format, args...)})
		}
		fields := []struct{ name, value string }{{"id", it.ID}, {"title", it.Title}, {"status", it.Status}}
		if it.Type == "story" {
			fields = append(fields, struct{ name, value string }{"epic", it.Epic})
		}
		for _, f := range fields {
			if f.value == "" {
				add("falta el campo %s", f.name)
			}
		}
		if it.ID != "" {
			if !idPattern.MatchString(it.ID) {
				add("id con formato inválido: %s (se espera %s)", it.ID, idFormat)
			} else if first, dup := seen[it.ID]; dup {
				add("id %s duplicado en %s y %s", it.ID, first, it.Path)
			} else {
				seen[it.ID] = it.Path
			}
		}
		if it.Status != "" && !traceStatuses[it.Status] {
			add("status desconocido: %s (se espera %s)", it.Status, statusListLabel)
		}
		if it.Epic != "" && !epics[it.Epic] {
			add("épica inexistente: %s", it.Epic)
		}
		for _, req := range it.Requirements {
			switch {
			case !qualifiedReqID.MatchString(req):
				add("requisito con formato inválido: %s (se espera <tablero>#REQ-###)", req)
			case requirements != nil && !requirements[req]:
				add("requisito inexistente: %s", req)
			}
		}
	}
	// Order by path so the first of two duplicates is the earlier path.
	all := append(append([]TraceItem{}, idx.Epics...), idx.Stories...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].Path < all[j].Path })
	for _, it := range all {
		if it.Type == "epic" {
			check(it, epicID, "EP-###")
		} else {
			check(it, storyID, "US-###")
		}
	}
	sort.SliceStable(idx.Problems, func(i, j int) bool {
		if idx.Problems[i].Path != idx.Problems[j].Path {
			return idx.Problems[i].Path < idx.Problems[j].Path
		}
		return idx.Problems[i].Message < idx.Problems[j].Message
	})
	return idx, nil
}
