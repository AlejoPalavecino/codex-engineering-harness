package app

import (
	"context"
	"sync"
	"time"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
)

const (
	updateTimeout = 15 * time.Second
	// updateFresh keeps one opening of the app to one query, unless asked again.
	updateFresh = 6 * time.Hour
	maxNotes    = 16 << 10
)

// OutdatedProfile is an installed profile older than the published version.
type OutdatedProfile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Installed string `json:"installed"`
}

// UpdateNotice compares what is installed with the last stable release. It
// only informs: updating a profile keeps its own plan and confirmation, and
// the app never replaces itself.
type UpdateNotice struct {
	Latest string `json:"latest"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	Notes  string `json:"notes"`
	// App is the running version, "" in a local build.
	App         string            `json:"app"`
	AppOutdated bool              `json:"appOutdated"`
	Profiles    []OutdatedProfile `json:"profiles"`
}

// Updates asks GitHub for the last stable release.
type Updates struct {
	version string
	latest  func(context.Context) (manager.Release, error)
	clients func() []ProfileClient
	now     func() time.Time

	mu      sync.Mutex
	release manager.Release
	asked   time.Time
}

// NewUpdates compares against version, the one this build was published as.
func NewUpdates(version string, clients func() []ProfileClient) *Updates {
	return &Updates{version: version, latest: manager.Manager{}.Latest, clients: clients, now: time.Now}
}

// Check returns the notice. The release is remembered for a while; what is
// installed is always read again. force asks GitHub again.
func (u *Updates) Check(ctx context.Context, force bool) (UpdateNotice, error) {
	rel, err := u.lastRelease(ctx, force)
	if err != nil {
		return UpdateNotice{}, err
	}
	n := UpdateNotice{Latest: rel.Tag, Title: rel.Name, URL: rel.URL, Notes: cutText(rel.Body, maxNotes), App: u.version, Profiles: []OutdatedProfile{}}
	n.AppOutdated = older(u.version, rel.Tag)
	for _, c := range u.clients() {
		if older(c.Installed, rel.Tag) {
			n.Profiles = append(n.Profiles, OutdatedProfile{ID: c.ID, Name: c.Name, Installed: c.Installed})
		}
	}
	return n, nil
}

func (u *Updates) lastRelease(ctx context.Context, force bool) (manager.Release, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if !force && u.release.Tag != "" && u.now().Sub(u.asked) < updateFresh {
		return u.release, nil
	}
	ctx, cancel := context.WithTimeout(ctx, updateTimeout)
	defer cancel()
	rel, err := u.latest(ctx)
	if err != nil {
		return manager.Release{}, err
	}
	u.release, u.asked = rel, u.now()
	return rel, nil
}

// older is false when either version is unknown, so a local build or an
// unreadable profile never produces a notice.
func older(installed, latest string) bool {
	if installed == "" {
		return false
	}
	cmp, err := manager.Compare(installed, latest)
	return err == nil && cmp < 0
}

func cutText(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut, _ := splitValidUTF8([]byte(s[:limit]))
	return cut + "…"
}
