package main

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// REQ-010: the backend exposes no operation that writes in a project folder.
// Every exported method of the bound services is listed here with what it may
// change; a new method fails this test until it is reviewed and added.
// ServiceShutdown is a Wails lifecycle hook, not callable from the frontend,
// and is listed because it is exported. Out of scope: the Wails runtime's own
// calls (browser, dialogs, clipboard), which the frontend does not use; it
// only uses Call.ByName on these services and Events.On. The «Copiar» button
// writes the system clipboard through the browser's navigator.clipboard, never
// a project file.
var serviceInventory = map[string]map[string]string{
	"ProjectsService": {
		"List":       "lee la lista de la app",
		"Add":        "escribe solo la lista de la app (configuración del usuario)",
		"Remove":     "escribe solo la lista de la app; nunca la carpeta",
		"PickFolder": "abre el selector nativo; no escribe",
	},
	"DocsService": {
		"List":            "git ls-files en el proyecto; solo lectura",
		"Read":            "lee un .md contenido en el proyecto",
		"ReadImage":       "lee una imagen contenida en el proyecto como data: URL",
		"Watch":           "observa el proyecto abierto; solo lectura",
		"OpenExternal":    "abre un enlace http/https en el navegador",
		"ServiceShutdown": "hook de cierre (no expuesto): detiene el observador",
	},
	"TaskboardsService": {
		"List":  "lee odd/tasks/*.md",
		"Check": "corre el taskboard.py del perfil con python -I; solo lectura",
	},
	"GitHubService": {
		"Open": "gh pr list / gh issue list en el proyecto; solo lectura",
	},
	"TraceService": {
		"Graph":        "lee documentos y tableros, y corre taskboard.py check --current del perfil; solo lectura",
		"PullRequests": "gh pr list --state all en el proyecto; solo lectura",
	},
	"EnvironmentsService": {
		"Pipeline": "lee .chuli/environments.json, tableros y documentos; git ls-remote, cat-file y rev-list; gh pr list y gh api de solo lectura; solo lectura",
		"Levels":   "lee .github/workflows, manifiestos y .chuli/environments.json; git ls-remote; gh de solo lectura; no aplica propuestas",
	},
	"ProfileService": {
		"Clients":         "lee el estado del perfil del usuario",
		"Doctor":          "verificador de solo lectura del perfil",
		"Prepare":         "arma un plan sin tocar el perfil",
		"Apply":           "cambia el perfil del usuario (no proyectos), con plan confirmado",
		"Discard":         "descarta un plan pendiente",
		"ServiceShutdown": "hook de cierre (no expuesto): cancela lecturas, espera la operación en curso y borra los planes pendientes",
	},
}

func TestServicesExposeNoProjectWrites(t *testing.T) {
	services := []any{&ProjectsService{}, &DocsService{}, &TaskboardsService{}, &GitHubService{}, &TraceService{}, &EnvironmentsService{}, &ProfileService{}}
	seen := map[string]bool{}
	for _, svc := range services {
		typ := reflect.TypeOf(svc)
		name := typ.Elem().Name()
		seen[name] = true
		known, ok := serviceInventory[name]
		if !ok {
			t.Errorf("servicio sin inventario: %s", name)
			continue
		}
		var methods []string
		for i := 0; i < typ.NumMethod(); i++ {
			methods = append(methods, typ.Method(i).Name)
		}
		sort.Strings(methods)
		for _, m := range methods {
			if _, ok := known[m]; !ok {
				t.Errorf("%s.%s no está revisado: decidí si escribe en un proyecto y sumalo al inventario", name, m)
			}
		}
		for m := range known {
			if _, ok := typ.MethodByName(m); !ok {
				t.Errorf("%s.%s ya no existe: quitalo del inventario", name, m)
			}
		}
	}
	for name := range serviceInventory {
		if !seen[name] {
			t.Errorf("el inventario nombra %s, que la prueba no revisa", name)
		}
	}

	// A service registered in main.go but missing above would go unchecked.
	// Counting the constructor calls is a coarse guard: it catches a new
	// registration written the same way main.go registers all of them.
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(src), "application.NewService("); n != len(services) {
		t.Errorf("main.go registra %d servicios y la prueba revisa %d", n, len(services))
	}
}
