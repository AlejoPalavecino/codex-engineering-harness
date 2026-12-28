package manager

import (
	"slices"
	"testing"
)

func shownModels(options []ModelOption) (ids, names []string) {
	for _, o := range options {
		if !o.Older {
			ids, names = append(ids, o.ID), append(names, o.Name)
		}
	}
	return ids, names
}

func TestModelOptionsShowTheTwoNewestOfEachFamily(t *testing.T) {
	claude := []string{
		"claude-opus-5-6", "claude-fable-5-2", "claude-sonnet-5-6", "claude-haiku-5-5", "claude-opus-5-5",
		"claude-sonnet-5-5", "claude-fable-5-1", "claude-haiku-4-5-20251001", "claude-sonnet-5", "claude-opus-5",
		"claude-fable-5", "claude-opus-4-8", "inherit",
	}
	ids, names := shownModels(ModelOptions("claude", "chuli_worker", claude, nil))
	if want := []string{
		"opus", "claude-opus-5-6", "claude-opus-5-5", "claude-fable-5-2", "claude-fable-5-1",
		"sonnet", "claude-sonnet-5-6", "claude-sonnet-5-5", "haiku", "claude-haiku-5-5", "claude-haiku-4-5-20251001", "inherit",
	}; !slices.Equal(ids, want) {
		t.Fatalf("claude = %v", ids)
	}
	if names[0] != "Opus (más nuevo)" || names[1] != "Opus 5.6" || names[10] != "Haiku 4.5" {
		t.Fatalf("nombres = %v", names)
	}

	ids, names = shownModels(ModelOptions("codex", "orchestrator", []string{"gpt-6-astra", "gpt-6.2-astra", "gpt-6.3-astra", "gpt-6-luna", "gpt-reserve"}, nil))
	if !slices.Equal(ids, []string{"gpt-6.3-astra", "gpt-6.2-astra", "gpt-6-luna", "gpt-reserve"}) || names[0] != "GPT-6.3 Astra" {
		t.Fatalf("codex = %v %v", ids, names)
	}
	// Versions compare as numbers, not as text.
	ids, _ = shownModels(ModelOptions("codex", "orchestrator", []string{"gpt-6.9-sol", "gpt-6.10-sol", "gpt-6.2-sol"}, nil))
	if !slices.Equal(ids, []string{"gpt-6.10-sol", "gpt-6.9-sol"}) {
		t.Fatalf("orden numérico = %v", ids)
	}
}

func TestModelOptionsGroupAGYEfforts(t *testing.T) {
	c, _ := FindClient("agy")
	ids := append(slices.Clone(c.Models), "gemini-3.8-flash-medium", "gemini-3.7-flash-medium", "gemini-3.6-flash-medium")
	options := ModelOptions("agy", "orchestrator", ids, c.Labels)
	_, names := shownModels(options)
	if want := []string{
		"Orchestrator (Neon)", "Orchestrator (Carbon)", "Gemini Neon", "Gemini Carbon", "Gemini Helium", "Gemini Hydrogen", "Igual que la sesión",
	}; !slices.Equal(names[:7], want) || len(names) != 9 {
		t.Fatalf("agy = %v", names)
	}
	neon := options[2]
	if neon.ID != "gemini-4-neon-high" || neon.Variants["low"] != "gemini-4-neon-low" || !neon.Has("gemini-4-neon-xhigh") || options[0].Variants != nil {
		t.Fatalf("variantes = %+v", neon)
	}
}

func TestModelNameOfAModelNoLongerListed(t *testing.T) {
	for id, want := range map[string]string{"orchestrator-argon": "Orchestrator (Argon)", "gemini-4-argon": "Gemini Argon", "flash_lite": "Flash Lite", "otro-high": "otro-high"} {
		if got := ModelName("agy", id, ""); got != want {
			t.Errorf("%s = %q, esperaba %q", id, got, want)
		}
	}
}

// A preset must never use a model its own selector hides or cannot name.
func TestPresetsUseShownModels(t *testing.T) {
	for _, c := range Clients() {
		for _, p := range c.Presets {
			for role, rm := range p.Roles {
				options := ModelOptions(c.ID, role, c.Models, c.Labels)
				at := slices.IndexFunc(options, func(o ModelOption) bool { return o.Has(rm.Model) })
				if at < 0 || options[at].Older {
					t.Errorf("%s/%s/%s usa %s, que el selector no muestra", c.ID, p.ID, role, rm.Model)
				}
				if rm.Label != "" && rm.Label != c.Labels[rm.Model] {
					t.Errorf("%s/%s: etiqueta %q, el catálogo dice %q", c.ID, p.ID, rm.Label, c.Labels[rm.Model])
				}
			}
		}
	}
	agy, _ := FindClient("agy")
	for _, id := range agy.Models {
		if id != "inherit" && !validAGYModelLabel(agy.Labels[id]) {
			t.Errorf("%s no tiene una etiqueta válida", id)
		}
	}
}
