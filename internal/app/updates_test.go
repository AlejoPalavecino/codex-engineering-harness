package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
)

func updatesFor(version, tag string, clients ...ProfileClient) (*Updates, *int) {
	asked := 0
	u := NewUpdates(version, func() []ProfileClient { return clients })
	u.latest = func(context.Context) (manager.Release, error) {
		asked++
		return manager.Release{Tag: tag, Name: "Chuli " + tag, URL: "https://github.com/x/y/releases/tag/" + tag, Body: "Novedades"}, nil
	}
	return u, &asked
}

func TestUpdatesReportsWhatIsOlder(t *testing.T) {
	u, _ := updatesFor("3.0.0", "v3.1.0",
		ProfileClient{ID: "codex", Name: "Codex", Installed: "3.0.0"},
		ProfileClient{ID: "claude", Name: "Claude", Installed: "3.1.0"},
		ProfileClient{ID: "agy", Name: "AGY"})
	n, err := u.Check(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !n.AppOutdated || n.Latest != "v3.1.0" || len(n.Profiles) != 1 || n.Profiles[0].ID != "codex" {
		t.Fatalf("aviso inesperado: %+v", n)
	}
}

func TestUpdatesStaysQuietWhenNothingIsOlder(t *testing.T) {
	for _, version := range []string{"", "3.1.0", "3.2.0", "local"} {
		u, _ := updatesFor(version, "v3.1.0", ProfileClient{ID: "codex", Installed: "3.1.0"}, ProfileClient{ID: "agy", Installed: "ilegible"})
		n, err := u.Check(context.Background(), false)
		if err != nil || n.AppOutdated || len(n.Profiles) != 0 {
			t.Fatalf("versión %q: %+v, %v", version, n, err)
		}
	}
}

func TestUpdatesAsksOncePerPeriodUnlessForced(t *testing.T) {
	u, asked := updatesFor("3.0.0", "v3.1.0")
	now := time.Unix(1000, 0)
	u.now = func() time.Time { return now }
	check := func(force bool, want int) {
		t.Helper()
		if _, err := u.Check(context.Background(), force); err != nil || *asked != want {
			t.Fatalf("consultas %d, se esperaban %d (%v)", *asked, want, err)
		}
	}
	check(false, 1)
	check(false, 1)
	check(true, 2)
	now = now.Add(updateFresh)
	check(false, 3)
}

func TestUpdatesFailureIsNotRemembered(t *testing.T) {
	u, _ := updatesFor("3.0.0", "v3.1.0")
	ok := u.latest
	u.latest = func(context.Context) (manager.Release, error) { return manager.Release{}, errors.New("sin red") }
	if _, err := u.Check(context.Background(), false); err == nil {
		t.Fatal("se esperaba el error de red")
	}
	u.latest = ok
	if n, err := u.Check(context.Background(), false); err != nil || !n.AppOutdated {
		t.Fatalf("no se recuperó: %+v, %v", n, err)
	}
}

func TestCutTextKeepsValidUTF8(t *testing.T) {
	got := cutText(strings.Repeat("ñ", 10), 5)
	if !utf8.ValidString(got) || got != "ññ…" {
		t.Fatalf("recorte inválido: %q", got)
	}
}
