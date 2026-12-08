package app

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const envPath = ".chuli/environments.json"

// The example of the v3.1 Corte 2 spec, REQ-001.
const specEnvironments = `{
  "version": 1,
  "stages": [
    { "name": "dev", "branch": "develop" },
    { "name": "preprod", "branch": "release" },
    { "name": "prod", "deployment": "production", "branch": "main" }
  ]
}`

// v3.1 Corte 2 REQ-001: the spec example gives its stages in promotion
// order with their signal; a deployment stage keeps its deploy branch.
func TestReadEnvironmentsParsesTheSpecExample(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, envPath, specEnvironments)
	env, err := ReadEnvironments(repo)
	if err != nil {
		t.Fatal(err)
	}
	want := Environments{Path: envPath, Found: true, Problems: []TraceProblem{}, Stages: []Stage{
		{Name: "dev", Signal: "branch", Branch: "develop"},
		{Name: "preprod", Signal: "branch", Branch: "release"},
		{Name: "prod", Signal: "deployment", Deployment: "production", Branch: "main"},
	}}
	if !reflect.DeepEqual(env, want) {
		t.Fatalf("got  %+v\nwant %+v", env, want)
	}
}

// v3.1 Corte 2 REQ-001: a tag pattern is a signal too, and CRLF files read
// the same.
func TestReadEnvironmentsAcceptsTagStages(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, envPath, "{\r\n\"version\": 1,\r\n\"stages\": [{\"name\": \"staging\", \"branch\": \"main\"}, {\"name\": \"prod-2\", \"tag\": \"v*\"}]\r\n}\r\n")
	env, err := ReadEnvironments(repo)
	if err != nil {
		t.Fatal(err)
	}
	want := []Stage{{Name: "staging", Signal: "branch", Branch: "main"}, {Name: "prod-2", Signal: "tag", Tag: "v*"}}
	if len(env.Problems) != 0 || !reflect.DeepEqual(env.Stages, want) {
		t.Fatalf("stages = %+v, problemas = %s", env.Stages, fmtProblems(env.Problems))
	}
}

// v3.1 Corte 2 REQ-001: without the file the result says so, with no error
// and no problems; the tab then shows the guided levels.
func TestReadEnvironmentsWithoutFile(t *testing.T) {
	env, err := ReadEnvironments(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if env.Found || len(env.Stages) != 0 || len(env.Problems) != 0 || env.Path != envPath {
		t.Fatalf("env = %+v", env)
	}
}

// v3.1 Corte 2 REQ-001: every invalid file gives the exact reason, and the
// valid stages stay.
func TestReadEnvironmentsReportsProblems(t *testing.T) {
	cases := []struct {
		name, file string
		stages     []string
		problems   []string
	}{
		{"JSON ilegible", `{"version": 1, "stages": [`, nil, []string{"JSON ilegible: unexpected end of JSON input"}},
		{"no es un objeto", `[1, 2]`, nil, []string{"JSON ilegible: se espera un objeto con version y stages"}},
		{"version desconocida", `{"version": 2, "stages": []}`, nil, []string{"version desconocida: 2 (se espera 1)"}},
		{"sin version", `{"stages": [{"name": "a", "branch": "a"}, {"name": "b", "branch": "b"}]}`, nil, []string{"falta el campo version"}},
		{"campo desconocido arriba", `{"version": 1, "extra": true, "stages": [{"name": "a", "branch": "a"}, {"name": "b", "branch": "b"}]}`, []string{"a", "b"}, []string{"campo desconocido: extra"}},
		{"sin stages", `{"version": 1}`, nil, []string{"falta el campo stages", "hacen falta al menos dos etapas válidas"}},
		{"stages no es lista", `{"version": 1, "stages": {"a": 1}}`, nil, []string{"stages debe ser una lista de etapas", "hacen falta al menos dos etapas válidas"}},
		{"sin señal", `{"version": 1, "stages": [{"name": "a", "branch": "a"}, {"name": "b"}, {"name": "c", "tag": "v*"}]}`, []string{"a", "c"}, []string{"etapa 2 (b): falta la señal (branch, tag o deployment)"}},
		{"dos señales", `{"version": 1, "stages": [{"name": "a", "branch": "a", "tag": "v*"}, {"name": "b", "tag": "v*", "deployment": "prod"}, {"name": "c", "branch": "c"}, {"name": "d", "branch": "d"}]}`, []string{"c", "d"}, []string{"etapa 1 (a): tiene dos señales: branch y tag", "etapa 2 (b): tiene dos señales: deployment y tag"}},
		{"nombre repetido", `{"version": 1, "stages": [{"name": "a", "branch": "a"}, {"name": "b", "branch": "b"}, {"name": "a", "branch": "c"}]}`, []string{"a", "b"}, []string{"etapa 3 (a): nombre repetido"}},
		{"nombre inválido", `{"version": 1, "stages": [{"name": "Dev", "branch": "a"}, {"branch": "b"}, {"name": "c", "branch": "c"}, {"name": "d", "branch": "d"}]}`, []string{"c", "d"}, []string{"etapa 1 (Dev): nombre con formato inválido (minúsculas, números y -)", "etapa 2: falta el campo name"}},
		{"campo desconocido en etapa", `{"version": 1, "stages": [{"name": "a", "branch": "a", "url": "x"}, {"name": "b", "branch": "b"}, {"name": "c", "branch": "c"}]}`, []string{"b", "c"}, []string{"etapa 1 (a): campo desconocido: url"}},
		{"valor que no es texto", `{"version": 1, "stages": [{"name": "a", "branch": 3}, {"name": "b", "branch": "b"}, {"name": "c", "branch": "c"}]}`, []string{"b", "c"}, []string{"etapa 1 (a): branch debe ser texto"}},
		{"valor como opción", `{"version": 1, "stages": [{"name": "a", "branch": "--upload-pack=x"}, {"name": "b", "tag": "-v*"}, {"name": "c", "branch": "c"}, {"name": "d", "deployment": "prod", "branch": "a..b"}, {"name": "e", "branch": "e"}]}`, []string{"c", "e"}, []string{"etapa 1 (a): branch con formato inválido: --upload-pack=x", "etapa 2 (b): tag con formato inválido: -v*", "etapa 4 (d): branch con formato inválido: a..b"}},
		{"una sola etapa", `{"version": 1, "stages": [{"name": "prod", "branch": "main"}]}`, []string{"prod"}, []string{"hacen falta al menos dos etapas válidas"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := t.TempDir()
			writeFile(t, repo, envPath, c.file)
			env, err := ReadEnvironments(repo)
			if err != nil {
				t.Fatal(err)
			}
			var names, msgs []string
			for _, s := range env.Stages {
				names = append(names, s.Name)
			}
			for _, p := range env.Problems {
				if p.Path != envPath {
					t.Errorf("problema con ruta %q", p.Path)
				}
				msgs = append(msgs, p.Message)
			}
			if !env.Found || !reflect.DeepEqual(names, c.stages) || !reflect.DeepEqual(msgs, c.problems) {
				t.Errorf("etapas = %q, problemas = %q\nwant  %q, %q", names, msgs, c.stages, c.problems)
			}
		})
	}
}

// v3.1 Corte 2 REQ-001 and REQ-008: a file reached through a link is not
// read, and the problem never names an absolute path.
func TestReadEnvironmentsRefusesLinks(t *testing.T) {
	outside := t.TempDir()
	writeFile(t, outside, "environments.json", specEnvironments)
	repo := t.TempDir()
	if !linkDir(t, outside, filepath.Join(repo, ".chuli")) {
		t.Skip("no se pudo crear el enlace")
	}
	env, err := ReadEnvironments(repo)
	if err != nil {
		t.Fatal(err)
	}
	want := []TraceProblem{{Path: envPath, Message: "el archivo pasa por un enlace o sale del proyecto"}}
	if !env.Found || len(env.Stages) != 0 || !reflect.DeepEqual(env.Problems, want) {
		t.Fatalf("env = %+v", env)
	}
}

// v3.1 Corte 2 REQ-001: an oversized file is refused before parsing.
func TestReadEnvironmentsRefusesHugeFiles(t *testing.T) {
	repo := t.TempDir()
	writeFile(t, repo, envPath, "")
	big := make([]byte, maxEnvironmentsBytes+1)
	for i := range big {
		big[i] = ' '
	}
	if err := os.WriteFile(filepath.Join(repo, ".chuli", "environments.json"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	env, err := ReadEnvironments(repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(env.Problems) != 1 || env.Problems[0].Message != "el archivo supera el tamaño máximo de 256 KB" {
		t.Fatalf("problemas = %s", fmtProblems(env.Problems))
	}
}
