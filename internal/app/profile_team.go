package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
)

const (
	catalogTimeout   = 10 * time.Second
	preflightTimeout = 10 * time.Second
)

// ModelCatalog lists what a client accepts for each kind of role. Source says
// where the list came from; it never claims which model a session runs.
type ModelCatalog struct {
	Source       string                `json:"source"`
	Orchestrator []manager.ModelOption `json:"orchestrator"`
	Specialists  []manager.ModelOption `json:"specialists"`
	Efforts      []string              `json:"efforts"`
	// Names has the readable name of models a team uses, listed or not.
	Names map[string]string `json:"names"`
	// ExactOrchestrator: a listed orchestrator model without variants already
	// fixes its effort.
	ExactOrchestrator bool `json:"exactOrchestrator"`
}

// ProfilePreflight says whether the installer's requirements are present.
type ProfilePreflight struct {
	PowerShellOK bool   `json:"powerShellOK"`
	PythonOK     bool   `json:"pythonOK"`
	Detail       string `json:"detail"`
}

// SavedTeam is a named role assignment, shared with the Manager.
type SavedTeam struct {
	Name  string                       `json:"name"`
	Roles map[string]manager.RoleModel `json:"roles"`
}

// ProfileProgress is a stage of a running Apply.
type ProfileProgress struct {
	Token string `json:"token"`
	Stage string `json:"stage"`
	Label string `json:"label"`
}

// Roles lists the roles a team assigns a model to.
func (s *Profiles) Roles() []manager.RoleSpec { return manager.Roles() }

// Models reads the client's own catalog, or Chuli's bundled one.
func (s *Profiles) Models(ctx context.Context, client string) (ModelCatalog, error) {
	m, err := s.manager(client)
	if err != nil {
		return ModelCatalog{}, err
	}
	spec, _ := manager.FindClient(client)
	ctx, cancel := s.readOnly(ctx, catalogTimeout)
	defer cancel()
	ids, source, labels := m.AvailableModelCatalog(ctx, spec)
	names := map[string]string{}
	addNames := func(team map[string]manager.RoleModel) {
		for _, rm := range team {
			label := rm.Label
			if label == "" {
				label = labels[rm.Model]
			}
			names[rm.Model] = manager.ModelName(client, rm.Model, label)
		}
	}
	for _, p := range spec.Presets {
		addNames(p.Roles)
	}
	addNames(s.recordedRoles(client))
	return ModelCatalog{
		Names:        names,
		Source:       source,
		Orchestrator: manager.ModelOptions(client, "orchestrator", ids, labels),
		Specialists:  manager.ModelOptions(client, "chuli_worker", ids, labels),
		Efforts:      spec.Efforts,

		ExactOrchestrator: client == "agy",
	}, nil
}

// Preflight checks PowerShell and Python without changing anything.
func (s *Profiles) Preflight(ctx context.Context) ProfilePreflight {
	ctx, cancel := s.readOnly(ctx, preflightTimeout)
	defer cancel()
	r := manager.CheckRuntimePreflight(ctx)
	return ProfilePreflight{PowerShellOK: r.PowerShellOK, PythonOK: r.PythonOK, Detail: r.Detail}
}

// Saved lists the person's named teams for a client.
func (s *Profiles) Saved(client string) ([]SavedTeam, error) {
	m, err := s.manager(client)
	if err != nil {
		return nil, err
	}
	s.saved.Lock()
	defer s.saved.Unlock()
	return savedTeams(m, client)
}

func savedTeams(m manager.Manager, client string) ([]SavedTeam, error) {
	list, err := m.ListSavedProfiles(client)
	if err != nil {
		return nil, err
	}
	out := make([]SavedTeam, 0, len(list))
	for _, p := range list {
		out = append(out, SavedTeam{Name: p.Name, Roles: p.RoleModels})
	}
	return out, nil
}

// SaveTeam stores a named team in the user's Chuli configuration. It does not
// touch the client's profile. An existing name needs replace.
func (s *Profiles) SaveTeam(client, name string, roles map[string]manager.RoleModel, replace bool) error {
	m, err := s.manager(client)
	if err != nil {
		return err
	}
	if err := manager.ValidateTeam(client, roles, s.recordedRoles(client)); err != nil {
		return err
	}
	s.saved.Lock()
	defer s.saved.Unlock()
	if !replace {
		list, err := savedTeams(m, client)
		if err != nil {
			return err
		}
		for _, t := range list {
			if strings.EqualFold(t.Name, strings.TrimSpace(name)) {
				return fmt.Errorf("ya existe un perfil llamado %q", t.Name)
			}
		}
	}
	return m.SaveProfile(client, name, roles)
}

// recordedRoles is the team the installer recorded for a client.
func (s *Profiles) recordedRoles(client string) map[string]manager.RoleModel {
	for _, st := range (manager.Manager{Source: s.source}).DetectClients() {
		if st.Spec.ID == client {
			return st.RoleModels
		}
	}
	return nil
}

// withoutStaleLabel drops an AGY label unless it is the recorded one for the
// same choice. AGY uses the label, so a stale one would win over the model
// shown; without it the Manager asks AGY for the exact name.
func withoutStaleLabel(team, recorded map[string]manager.RoleModel) map[string]manager.RoleModel {
	orch := team["orchestrator"]
	if orch.Label == "" || orch == recorded["orchestrator"] {
		return team
	}
	team = maps.Clone(team)
	orch.Label = ""
	team["orchestrator"] = orch
	return team
}

// DeleteTeam removes a named team. Installed profiles keep their models.
func (s *Profiles) DeleteTeam(client, name string) error {
	m, err := s.manager(client)
	if err != nil {
		return err
	}
	s.saved.Lock()
	defer s.saved.Unlock()
	return m.DeleteSavedProfile(client, name)
}

// managerAction maps a request to the Manager's action and options.
func managerAction(req ProfileRequest, installed string, local bool) (manager.PrepareOptions, error) {
	opts := manager.PrepareOptions{Action: "latest", AdoptGentleRouting: req.AdoptGentle}
	switch req.Action {
	case "rollback":
		if req.AdoptGentle {
			return opts, errors.New("rollback no admite adopción de Gentle")
		}
		if req.Preset != "" || len(req.Roles) > 0 {
			return opts, errors.New("rollback no admite cambiar modelos")
		}
		opts.Action = "rollback"
	case "models":
		// Same path as the Manager: the installed version, never an upgrade.
		if installed == "" {
			return opts, errors.New("no hay un perfil instalado; usá Instalar primero")
		}
		if req.Preset == "" && len(req.Roles) == 0 {
			return opts, errors.New("elegí un equipo o cambiá algún modelo")
		}
		opts.Action, opts.ConfigureModels = "apply-local", true
	case "install", "update":
		if local {
			opts.Action = "local"
		}
	default:
		return opts, fmt.Errorf("acción no soportada: %q", req.Action)
	}
	return opts, nil
}
