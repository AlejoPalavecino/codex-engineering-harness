package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"sort"
	"strings"
)

// environmentsFile is where a project declares its environments
// (v3.1 Corte 2 REQ-001, decision E1).
const environmentsFile = ".chuli/environments.json"

// maxEnvironmentsBytes bounds how much of the file is read; a real one is a
// few hundred bytes.
const maxEnvironmentsBytes = 256 << 10

// Stage is one environment of the promotion pipeline. Signal says how the
// app recognises what is in it: "branch", "tag" or "deployment". A
// deployment stage may also name the Branch it deploys from.
type Stage struct {
	Name       string `json:"name"`
	Signal     string `json:"signal"`
	Branch     string `json:"branch,omitempty"`
	Tag        string `json:"tag,omitempty"`
	Deployment string `json:"deployment,omitempty"`
}

// Environments is the project's environments file as read. Found is false
// when the project has none. Stages holds only the valid stages, in
// promotion order; every error is a problem and never fails the read.
type Environments struct {
	Path     string         `json:"path"`
	Found    bool           `json:"found"`
	Stages   []Stage        `json:"stages"`
	Problems []TraceProblem `json:"problems"`
}

var (
	stageName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	// Values reach git and gh as arguments and the proposals as text, so
	// they never start with "-" and stay within plain ref characters.
	branchValue     = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._/-]*$`)
	tagValue        = regexp.MustCompile(`^[A-Za-z0-9_*][A-Za-z0-9._/*-]*$`)
	deploymentValue = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._ -]*$`)
	stageFields     = map[string]bool{"name": true, "branch": true, "tag": true, "deployment": true}
)

// ReadEnvironments reads and validates the environments file of the project
// at root. It returns an error only when root itself is unusable.
func ReadEnvironments(root string) (Environments, error) {
	env := Environments{Path: environmentsFile, Stages: []Stage{}, Problems: []TraceProblem{}}
	problem := func(msg string) {
		env.Problems = append(env.Problems, TraceProblem{Path: environmentsFile, Message: msg})
	}

	full, err := resolveFileInside(root, environmentsFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return env, nil
	case errors.Is(err, ErrPathOutsideProject):
		env.Found = true
		problem("el archivo pasa por un enlace o sale del proyecto")
		return env, nil
	case err != nil && !isDir(root):
		return env, err
	case err != nil:
		env.Found = true
		problem("no se pudo leer el archivo")
		return env, nil
	}
	env.Found = true
	data, err := readBounded(full, maxEnvironmentsBytes)
	if err != nil {
		problem(err.Error())
		return env, nil
	}

	var top map[string]json.RawMessage
	if !json.Valid(data) {
		var anything any
		err := json.Unmarshal(data, &anything)
		problem("JSON ilegible: " + err.Error())
		return env, nil
	}
	if json.Unmarshal(data, &top) != nil || top == nil {
		problem("JSON ilegible: se espera un objeto con version y stages")
		return env, nil
	}
	rawVersion, ok := top["version"]
	if !ok {
		problem("falta el campo version")
		return env, nil
	}
	if v := strings.TrimSpace(string(rawVersion)); v != "1" {
		problem("version desconocida: " + v + " (se espera 1)")
		return env, nil
	}
	for _, k := range sortedKeys(top) {
		if k != "version" && k != "stages" {
			problem("campo desconocido: " + k)
		}
	}

	var raws []json.RawMessage
	if rawStages, ok := top["stages"]; !ok {
		problem("falta el campo stages")
	} else if json.Unmarshal(rawStages, &raws) != nil {
		problem("stages debe ser una lista de etapas")
		raws = nil
	}
	seen := map[string]bool{}
	for i, raw := range raws {
		stage, msgs := readStage(raw)
		label := fmt.Sprintf("etapa %d", i+1)
		if stage.Name != "" {
			label += " (" + stage.Name + ")"
		}
		if len(msgs) == 0 && seen[stage.Name] {
			msgs = append(msgs, "nombre repetido")
		}
		for _, m := range msgs {
			problem(label + ": " + m)
		}
		if len(msgs) == 0 {
			seen[stage.Name] = true
			env.Stages = append(env.Stages, stage)
		}
	}
	if len(env.Stages) < 2 {
		problem("hacen falta al menos dos etapas válidas")
	}
	return env, nil
}

// readStage decodes one stage and lists what is wrong with it, in a stable
// order: unknown fields, non-text values, name, then signals.
func readStage(raw json.RawMessage) (Stage, []string) {
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil || obj == nil {
		return Stage{}, []string{"debe ser un objeto"}
	}
	var msgs []string
	vals := map[string]string{}
	for _, k := range sortedKeys(obj) {
		if !stageFields[k] {
			msgs = append(msgs, "campo desconocido: "+k)
			continue
		}
		var s string
		if json.Unmarshal(obj[k], &s) != nil {
			msgs = append(msgs, k+" debe ser texto")
			continue
		}
		vals[k] = s
	}
	st := Stage{Name: vals["name"], Branch: vals["branch"], Tag: vals["tag"], Deployment: vals["deployment"]}
	if _, has := obj["name"]; !has {
		msgs = append(msgs, "falta el campo name")
	} else if name, ok := vals["name"]; ok && !stageName.MatchString(name) {
		msgs = append(msgs, "nombre con formato inválido (minúsculas, números y -)")
	}

	// With a deployment, branch is the branch it deploys from, not a signal.
	var signals []string
	if st.Deployment != "" {
		signals = append(signals, "deployment")
	} else if st.Branch != "" {
		signals = append(signals, "branch")
	}
	if st.Tag != "" {
		signals = append(signals, "tag")
	}
	sort.Strings(signals)
	switch len(signals) {
	case 0:
		// A signal with a non-text value was already reported.
		if !hasTypeError(msgs) {
			msgs = append(msgs, "falta la señal (branch, tag o deployment)")
		}
	case 1:
		st.Signal = signals[0]
	default:
		msgs = append(msgs, "tiene dos señales: "+strings.Join(signals, " y "))
	}
	for _, f := range []struct {
		field, value string
		re           *regexp.Regexp
	}{
		{"branch", st.Branch, branchValue}, {"tag", st.Tag, tagValue}, {"deployment", st.Deployment, deploymentValue},
	} {
		if f.value != "" && (!f.re.MatchString(f.value) || strings.Contains(f.value, "..") || strings.HasSuffix(f.value, "/")) {
			msgs = append(msgs, f.field+" con formato inválido: "+f.value)
		}
	}
	return st, msgs
}

func hasTypeError(msgs []string) bool {
	for _, m := range msgs {
		if strings.HasSuffix(m, " debe ser texto") {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// readBounded reads at most limit bytes of path; a larger file is an error
// that names no absolute path.
func readBounded(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New("no se pudo leer el archivo")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, errors.New("no se pudo leer el archivo")
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("el archivo supera el tamaño máximo de %d KB", limit>>10)
	}
	return data, nil
}
