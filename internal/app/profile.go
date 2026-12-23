package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
)

const (
	// planTTL bounds how long a reviewed plan may wait for confirmation.
	planTTL = 15 * time.Minute
	// prepareTimeout and doctorTimeout match the CLI (cmd/chuli). Like the
	// CLI, applying has no time limit: stopping the installer half way would
	// leave the profile worse than waiting.
	prepareTimeout = 3 * time.Minute
	doctorTimeout  = 2 * time.Minute
)

var errBusy = errors.New("hay otra operación del perfil en curso; esperá a que termine")

// PresetOption is a model preset a client offers.
type PresetOption struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Roles is the model of each role, so the person sees it before choosing.
	Roles map[string]manager.RoleModel `json:"roles"`
}

// ProfileClient is one supported client and the state of its profile.
type ProfileClient struct {
	ID            string         `json:"id"`
	Name          string         `json:"name"`
	Home          string         `json:"home"`
	Installed     string         `json:"installed"` // version, "" when not installed
	Presets       []PresetOption `json:"presets"`
	DefaultPreset string         `json:"defaultPreset"`
	Detected      bool           `json:"detected"` // folder, command or profile found
	// Preset and Roles are what the installer recorded, not what a session uses.
	Preset string                       `json:"preset"`
	Roles  map[string]manager.RoleModel `json:"roles"`
	Error  string                       `json:"error"`
}

// ProfileRequest asks for a plan. Action is install, update, models or
// rollback. Roles assigns every role a model, like `chuli install --role`.
type ProfileRequest struct {
	Client      string                       `json:"client"`
	Action      string                       `json:"action"`
	Preset      string                       `json:"preset"`
	Roles       map[string]manager.RoleModel `json:"roles"`
	AdoptGentle bool                         `json:"adoptGentle"`
}

// ProfilePlan is a reviewed plan waiting for confirmation. Without a Token
// nothing can be applied: GentleConflict plans only explain the conflict.
type ProfilePlan struct {
	Token          string `json:"token"`
	Client         string `json:"client"`
	Action         string `json:"action"`
	Version        string `json:"version"`
	Preset         string `json:"preset"`
	Adopt          bool   `json:"adopt"`
	Preview        string `json:"preview"`
	GentleConflict bool   `json:"gentleConflict"`
	Message        string `json:"message"`
}

// DoctorReport is the output of `chuli doctor`.
type DoctorReport struct {
	Output string `json:"output"`
	Error  string `json:"error"`
}

type pendingPlan struct {
	m       manager.Manager
	p       manager.Prepared
	client  string
	created time.Time
}

// Profiles runs the Manager's install, update, doctor and rollback for the
// app, through the same functions and steps as `chuli` (cmd/chuli manage):
// Prepare shows the plan, and only Apply with that plan's token changes the
// profile. Tokens are single use and expire.
type Profiles struct {
	// source is a trusted checkout used instead of official releases. Only
	// the equivalence tests set it; the app installs official releases.
	source string
	now    func() time.Time

	mu    sync.Mutex
	plans map[string]*pendingPlan
	// tools are the reviewed changes to MCP connections and skills.
	tools map[string]*pendingTool
	// busy allows one profile operation at a time: diagnosing or preparing
	// while a change is applied would read a half-written profile. Close
	// takes it for good.
	busy sync.Mutex
	// saved serializes the read-then-write of the person's named teams.
	saved sync.Mutex
	// OnProgress, when set before use, receives the stages of a running Apply.
	OnProgress func(ProfileProgress)
	// life ends when the app closes; it stops Prepare and Doctor.
	life context.Context
	end  context.CancelFunc
}

// NewProfiles installs and updates from official releases only.
func NewProfiles() *Profiles { return newProfiles("") }

func newProfiles(source string) *Profiles {
	life, end := context.WithCancel(context.Background())
	return &Profiles{source: source, now: time.Now, plans: map[string]*pendingPlan{}, tools: map[string]*pendingTool{}, life: life, end: end}
}

// readOnly bounds a Prepare or Doctor like the CLI and also stops it when the
// app closes: Wails does not cancel bound calls on quit.
func (s *Profiles) readOnly(ctx context.Context, limit time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	stop := context.AfterFunc(s.life, cancel)
	return ctx, func() { stop(); cancel() }
}

// Clients lists every supported client with its profile folder, installed
// version and presets.
func (s *Profiles) Clients() []ProfileClient {
	var out []ProfileClient
	for _, st := range (manager.Manager{Source: s.source}).DetectClients() {
		pc := ProfileClient{
			ID: st.Spec.ID, Name: st.Spec.Name, Home: st.Home, DefaultPreset: st.Spec.DefaultPreset,
			Installed: st.InstalledVersion, Detected: st.Detected, Preset: st.Preset, Roles: st.RoleModels,
			Presets: []PresetOption{}, Error: st.StateError,
		}
		for _, p := range st.Spec.Presets {
			pc.Presets = append(pc.Presets, PresetOption{ID: p.ID, Name: p.Name, Description: p.Description, Roles: p.Roles})
		}
		out = append(out, pc)
	}
	return out
}

func (s *Profiles) manager(client string) (manager.Manager, error) {
	if _, ok := manager.FindClient(client); !ok || client == "" {
		return manager.Manager{}, fmt.Errorf("cliente inválido %q (esperado codex, claude o agy)", client)
	}
	return manager.NewForClient(s.source, client)
}

// Doctor runs the read-only verifier, like `chuli doctor`.
func (s *Profiles) Doctor(ctx context.Context, client string) DoctorReport {
	m, err := s.manager(client)
	if err != nil {
		return DoctorReport{Error: err.Error()}
	}
	if !s.busy.TryLock() {
		return DoctorReport{Error: errBusy.Error()}
	}
	defer s.busy.Unlock()
	ctx, cancel := s.readOnly(ctx, doctorTimeout)
	defer cancel()
	out, err := m.Doctor(ctx)
	r := DoctorReport{Output: consoleText(out)}
	if err != nil {
		r.Error = consoleText(err.Error())
	}
	return r
}

// Prepare builds the plan for an action without changing the profile. A new
// plan for a client replaces that client's previous pending plan.
func (s *Profiles) Prepare(ctx context.Context, req ProfileRequest) (ProfilePlan, error) {
	m, err := s.manager(req.Client)
	if err != nil {
		return ProfilePlan{}, err
	}
	installed, err := m.Installed()
	if err != nil {
		return ProfilePlan{}, err
	}
	opts, err := managerAction(req, installed, m.Source != "")
	if err != nil {
		return ProfilePlan{}, err
	}
	if req.Preset != "" {
		_, roles, err := manager.DefaultRolesForPreset(req.Client, req.Preset)
		if err != nil {
			return ProfilePlan{}, err
		}
		m.Preset = req.Preset
		if len(req.Roles) == 0 {
			// The package resolves a name with its own catalog, which may be
			// older than the models this app shows for the same preset.
			req.Roles = roles
		}
	}
	if len(req.Roles) > 0 {
		recorded := s.recordedRoles(req.Client)
		if err := manager.ValidateTeam(req.Client, req.Roles, recorded); err != nil {
			return ProfilePlan{}, err
		}
		m.RoleModels = withoutStaleLabel(req.Roles, recorded)
	}
	if !s.busy.TryLock() {
		return ProfilePlan{}, errBusy
	}
	defer s.busy.Unlock()
	s.Discard(s.pendingFor(req.Client))

	ctx, cancel := s.readOnly(ctx, prepareTimeout)
	defer cancel()
	plan := ProfilePlan{Client: req.Client, Action: req.Action, Preset: req.Preset, Adopt: req.AdoptGentle}
	p, err := m.PrepareWithOptions(ctx, opts)
	if errors.Is(err, manager.ErrGentleConflict) {
		plan.GentleConflict = true
		plan.Message = "El perfil tiene un orquestador de Gentle. Chuli puede respaldarlo y ocupar su lugar; revisá ese plan aparte antes de confirmarlo."
		plan.Preview = consoleText(err.Error())
		return plan, nil
	}
	if err != nil {
		return ProfilePlan{}, errors.New(consoleText(err.Error()))
	}
	token, err := newToken()
	if err != nil {
		p.Cleanup()
		return ProfilePlan{}, err
	}
	plan.Token, plan.Version, plan.Preview = token, p.Version, consoleText(p.Preview)
	s.mu.Lock()
	s.plans[token] = &pendingPlan{m: m, p: p, client: req.Client, created: s.now()}
	s.mu.Unlock()
	return plan, nil
}

// Apply runs a plan returned by Prepare. It is the only way the app changes
// a profile; the UI calls it only after an explicit confirmation. A token is
// consumed even when applying fails, so a plan never runs twice.
func (s *Profiles) Apply(ctx context.Context, token string) (string, error) {
	if !s.busy.TryLock() {
		return "", errBusy // the plan stays pending
	}
	defer s.busy.Unlock()
	s.mu.Lock()
	pp, ok := s.plans[token]
	delete(s.plans, token)
	s.mu.Unlock()
	if !ok || token == "" {
		return "", errors.New("no hay un plan revisado para confirmar; prepará la acción de nuevo")
	}
	defer pp.p.Cleanup()
	if s.now().Sub(pp.created) > planTTL {
		return "", errors.New("el plan venció sin confirmarse; prepará la acción de nuevo")
	}
	// The Manager rejects the plan if the profile changed since it was
	// prepared. Closing the window does not stop a change half way.
	out, err := pp.m.ApplyWithProgress(context.WithoutCancel(ctx), pp.p, func(stage, label string) {
		if s.OnProgress != nil {
			s.OnProgress(ProfileProgress{Token: token, Stage: stage, Label: label})
		}
	})
	if err != nil {
		return consoleText(out), errors.New(consoleText(err.Error()))
	}
	return consoleText(out), nil
}

// Discard drops a pending plan without applying it.
func (s *Profiles) Discard(token string) {
	if token == "" {
		return
	}
	s.mu.Lock()
	pp, ok := s.plans[token]
	delete(s.plans, token)
	delete(s.tools, token)
	s.mu.Unlock()
	if ok {
		pp.p.Cleanup()
	}
}

// Close stops a running Prepare or Doctor, waits for a running Apply (a
// change is never cut half way), then discards every pending plan. Nothing
// runs afterwards.
func (s *Profiles) Close() {
	s.end()
	s.busy.Lock()
	s.mu.Lock()
	plans := s.plans
	s.plans, s.tools = map[string]*pendingPlan{}, map[string]*pendingTool{}
	s.mu.Unlock()
	for _, pp := range plans {
		pp.p.Cleanup()
	}
}

func (s *Profiles) pendingFor(client string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, pp := range s.plans {
		if pp.client == client {
			return token
		}
	}
	return ""
}

func newToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
