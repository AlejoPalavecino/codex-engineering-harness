package manager

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// recentVersions is how many versions of each model family people see.
const recentVersions = 2

// ModelOption is one line of a model selector. It only affects what is shown:
// a hidden older version is still valid wherever a model is accepted.
type ModelOption struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	// Older: there are at least two newer versions of the same family.
	Older bool `json:"older"`
	// Variants maps each effort to its exact ID, for AGY models that carry the
	// effort in the ID. ID is then the variant AGY lists first.
	Variants map[string]string `json:"variants,omitempty"`
}

// Has reports whether the option stands for a model ID.
func (o ModelOption) Has(id string) bool {
	if o.ID == id {
		return true
	}
	for _, v := range o.Variants {
		if v == id {
			return true
		}
	}
	return false
}

var (
	claudeModel = regexp.MustCompile(`^claude-([a-z]+)-(\d{1,2})(?:-(\d{1,2}))?(?:-\d{8})?$`)
	gptModel    = regexp.MustCompile(`^gpt-(\d{1,2})(?:\.(\d{1,2}))?((?:-[a-z]+)*)$`)
	geminiModel = regexp.MustCompile(`^gemini-(\d{1,2})(?:\.(\d{1,2}))?((?:-[a-z]+)+)$`)
)

type parsedModel struct {
	name, group string
	// family is empty when the ID has no version to compare.
	family  string
	version int
}

func title(s string) string {
	words := strings.Fields(strings.ReplaceAll(s, "-", " "))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

func versionOf(major, minor string) (int, string) {
	a, _ := strconv.Atoi(major)
	if minor == "" {
		return a * 100, major
	}
	b, _ := strconv.Atoi(minor)
	return a*100 + b, major + "." + minor
}

// parseModel reads family and version from an ID. An ID it does not recognize
// keeps its own name and is never hidden.
func parseModel(id string) parsedModel {
	switch id {
	case "inherit":
		return parsedModel{name: "Igual que la sesión"}
	case "opus", "sonnet", "haiku":
		return parsedModel{name: title(id) + " (más nuevo)", group: title(id)}
	case "pro", "flash", "flash_lite":
		return parsedModel{name: title(strings.ReplaceAll(id, "_", "-")), group: "Niveles de AGY"}
	}
	if m := claudeModel.FindStringSubmatch(id); m != nil {
		v, text := versionOf(m[2], m[3])
		return parsedModel{name: title(m[1]) + " " + text, group: title(m[1]), family: "claude-" + m[1], version: v}
	}
	if m := gptModel.FindStringSubmatch(id); m != nil {
		v, text := versionOf(m[1], m[2])
		group := title(m[3])
		name := strings.TrimSpace("GPT-" + text + " " + group)
		if group == "" {
			group = "GPT"
		}
		return parsedModel{name: name, group: group, family: "gpt" + m[3], version: v}
	}
	if m := geminiModel.FindStringSubmatch(id); m != nil {
		v, _ := versionOf(m[1], m[2])
		return parsedModel{name: id, family: "gemini" + m[3], version: v}
	}
	return parsedModel{name: id}
}

// splitAGYVariant separates the effort AGY puts at the end of an exact ID.
func splitAGYVariant(id string) (base, effort string) {
	for _, e := range []string{"low", "medium", "high", "xhigh", "max"} {
		if b, ok := strings.CutSuffix(id, "-"+e); ok {
			return b, e
		}
	}
	return id, ""
}

// AGYVariantEffort is the effort an exact AGY ID carries, or "".
func AGYVariantEffort(id string) string {
	_, effort := splitAGYVariant(id)
	return effort
}

// parseAGYModel names a model after AGY's own label, without its effort.
func parseAGYModel(base, effort, label string) parsedModel {
	p := parseModel(base)
	if label == "" {
		return p
	}
	p.name = label
	if i := strings.LastIndex(label, " ("); effort != "" && i > 0 {
		p.name = label[:i]
	}
	p.group = strings.Fields(label)[0]
	if p.group == "Orchestrator" {
		p.group = "Orquestadores"
	}
	return p
}

// ModelName is the readable name of a model. label is AGY's exact name, if any.
func ModelName(clientID, id, label string) string {
	if clientID != "agy" {
		return parseModel(id).name
	}
	if label == "" {
		if name := legacyAGYModels[id]; name != "" {
			return name
		}
		return parseModel(id).name
	}
	base, effort := splitAGYVariant(id)
	return parseAGYModel(base, effort, label).name
}

// ModelOptions turns a client's list into what a role's selector shows: grouped
// by family, newest first, one line per AGY model, and older versions marked.
func ModelOptions(clientID, role string, ids []string, labels map[string]string) []ModelOption {
	type entry struct {
		ModelOption
		parsedModel
	}
	var entries []entry
	variants := map[string]int{}
	for _, id := range RoleModelChoices(clientID, role, ids) {
		if clientID != "agy" || role != "orchestrator" {
			entries = append(entries, entry{ModelOption{ID: id}, parseModel(id)})
			continue
		}
		base, effort := splitAGYVariant(id)
		if at, ok := variants[base]; ok && effort != "" {
			entries[at].Variants[effort] = id
			continue
		}
		e := entry{ModelOption{ID: id}, parseAGYModel(base, effort, labels[id])}
		if effort != "" {
			e.Variants = map[string]string{effort: id}
			variants[base] = len(entries)
		}
		entries = append(entries, e)
	}

	versions := map[string][]int{}
	groups := map[string]int{}
	for i, e := range entries {
		if e.family != "" && !slices.Contains(versions[e.family], e.version) {
			versions[e.family] = append(versions[e.family], e.version)
		}
		if _, ok := groups[e.group]; e.group != "" && !ok {
			groups[e.group] = i
		}
	}
	for _, v := range versions {
		slices.SortFunc(v, func(a, b int) int { return b - a })
	}
	position := make(map[string]int, len(entries))
	for i, e := range entries {
		position[e.ModelOption.ID] = i
		if e.group != "" {
			position[e.ModelOption.ID] = groups[e.group]
		}
	}
	slices.SortStableFunc(entries, func(a, b entry) int {
		if d := position[a.ModelOption.ID] - position[b.ModelOption.ID]; d != 0 {
			return d
		}
		if clientID == "agy" {
			return 0 // AGY already ranks its list.
		}
		// An alias follows the newest version, so it goes before the numbered ones.
		if (a.family == "") != (b.family == "") {
			if a.family == "" {
				return -1
			}
			return 1
		}
		return b.version - a.version
	})

	out := make([]ModelOption, 0, len(entries))
	for _, e := range entries {
		o := e.ModelOption
		o.Name, o.Group = e.name, e.group
		if v := versions[e.family]; len(v) > recentVersions {
			o.Older = e.version < v[recentVersions-1]
		}
		out = append(out, o)
	}
	return out
}
