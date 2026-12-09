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

	chuliapp "github.com/AlejoPalavecino/codex-engineering-harness/v2/internal/app"
)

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
	profile := &ProfileService{profiles: chuliapp.NewProfiles()}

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
			application.NewService(profile),
		},
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "Chuli",
		Width:     1280,
		Height:    820,
		MinWidth:  900,
		MinHeight: 600,
		URL:       "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
