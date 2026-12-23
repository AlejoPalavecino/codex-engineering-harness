// Command chuli-app is the desktop shell of Chuli App (Wails v3).
//
// It lives in its own Go module so the Manager CLI and the root module's CI
// (`go test ./...`) do not depend on Wails or on the platform webview
// toolchains it needs (GTK/WebKit on Linux).
package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	chuliapp "github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/app"
)

// version is set by the release build; a local build has none and never says
// that it is out of date.
var version string

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	storePath, err := chuliapp.DefaultStorePath()
	if err != nil {
		log.Fatal(err)
	}
	store := chuliapp.NewProjectStore(storePath)
	projects := &ProjectsService{store: store}
	docs := &DocsService{store: store}
	boards := NewTaskboardsService(docs)
	github := &GitHubService{docs: docs}
	trace := &TraceService{docs: docs}
	environments := &EnvironmentsService{docs: docs}
	architecture := &ArchitectureService{docs: docs}
	profile := NewProfileService()
	sessions, err := NewSessionsService(store)
	if err != nil {
		log.Fatal(err)
	}

	app := application.New(application.Options{
		Name:        "Chuli",
		Description: "Ingeniería de software local, con trazabilidad y método.",
		Services: []application.Service{
			application.NewService(projects),
			application.NewService(docs),
			application.NewService(boards),
			application.NewService(github),
			application.NewService(trace),
			application.NewService(environments),
			application.NewService(architecture),
			application.NewService(profile),
			application.NewService(sessions),
		},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Chuli",
		Width:     1280,
		Height:    820,
		MinWidth:  900,
		MinHeight: 600,
		URL:       "/",
	})
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if sessions.shouldInterceptClose() {
			e.Cancel()
			sessions.notifyCloseRequested()
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
