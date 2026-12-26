package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/manager"
	"github.com/charmbracelet/x/ansi"
)

type modelsLoadedMsg struct {
	target, source string
	request        int
	ids            []string
	labels         map[string]string
}

func loadModelsCmd(mgr manager.Manager, request int) tea.Cmd {
	return func() tea.Msg {
		spec, _ := manager.FindClient(mgr.Target)
		ids, source, labels := mgr.AvailableModelCatalog(context.Background(), spec)
		return modelsLoadedMsg{target: mgr.Target, source: source, request: request, ids: ids, labels: labels}
	}
}

func (m model) choicesForRole(spec manager.ClientSpec, role string) []string {
	ids, labels := m.modelChoices, m.modelLabels
	if len(ids) == 0 {
		ids, labels = spec.Models, spec.Labels
	}
	current := m.mgr.RoleModels[role]
	var out []string
	for _, o := range manager.ModelOptions(spec.ID, role, ids, labels) {
		switch {
		case o.Has(current.Model):
			out = append(out, current.Model)
		case o.Older:
		case o.Variants[current.Effort] != "":
			out = append(out, o.Variants[current.Effort])
		default:
			out = append(out, o.ID)
		}
	}
	if current.Model != "" && !slices.Contains(out, current.Model) {
		out = append(out, current.Model)
	}
	return out
}

func (m model) modelLabel(spec manager.ClientSpec, id string) string {
	if label := m.modelLabels[id]; label != "" {
		return label
	}
	return spec.Labels[id]
}

// modelName is what people read; the exact ID stays in the picker.
func (m model) modelName(spec manager.ClientSpec, role string, rm manager.RoleModel) string {
	label := rm.Label
	if label == "" && spec.ID == "agy" && role == "orchestrator" {
		label = m.modelLabel(spec, rm.Model)
	}
	return manager.ModelName(spec.ID, rm.Model, label)
}

// effortFixed: AGY decides the effort, and the model has no variants to pick.
func (m model) effortFixed(role string, rm manager.RoleModel) bool {
	return m.mgr.Target == "agy" && role == "orchestrator" && rm.Label != "" && manager.AGYVariantEffort(rm.Model) == ""
}

func (m *model) setRoleModel(spec manager.ClientSpec, role, id string) {
	cur := m.mgr.RoleModels[role]
	agyOrchestrator := spec.ID == "agy" && role == "orchestrator"
	if cur.Model != id || cur.Label == "" {
		cur.Label = ""
		if agyOrchestrator {
			cur.Label = m.modelLabel(spec, id)
		}
	}
	cur.Model = id
	if agyOrchestrator {
		if effort := manager.AGYVariantEffort(id); slices.Contains(spec.Efforts, effort) {
			cur.Effort = effort
		}
	}
	if cur.Effort == "" && len(spec.Efforts) > 0 {
		cur.Effort = "medium"
	}
	m.mgr.RoleModels[role] = cur
	m.mgr.Preset = "custom"
	m.savedProfileIdx = -1
}

// variantsOf lists the exact AGY IDs of a model by effort.
func (m model) variantsOf(spec manager.ClientSpec, role, id string) map[string]string {
	ids := m.modelChoices
	if len(ids) == 0 {
		ids = spec.Models
	}
	for _, o := range manager.ModelOptions(spec.ID, role, ids, nil) {
		if o.Has(id) {
			return o.Variants
		}
	}
	return nil
}

const (
	modelsScreen     = "models"
	modelsSaveScreen = "models-save"
	rolePickerScreen = "models-role-picker"
)

func (m *model) ensureModelState() {
	target := m.mgr.Target
	if target == "" {
		target = "codex"
		m.mgr.Target = target
	}
	spec, ok := manager.FindClient(target)
	if !ok {
		spec, _ = manager.FindClient("codex")
	}
	if m.mgr.Preset == "" {
		m.mgr.Preset = spec.DefaultPreset
	}
	if len(m.mgr.RoleModels) == 0 {
		_, roles, err := manager.DefaultRolesForPreset(spec.ID, m.mgr.Preset)
		if err != nil {
			_, roles, _ = manager.DefaultRolesForPreset(spec.ID, spec.DefaultPreset)
			m.mgr.Preset = spec.DefaultPreset
		}
		m.mgr.RoleModels = roles
	}
}

func (m *model) reloadSavedProfiles() {
	target := m.mgr.Target
	if target == "" {
		target = "codex"
	}
	list, err := m.mgr.ListSavedProfiles(target)
	if err == nil {
		m.savedProfiles = list
	} else {
		m.savedProfiles = nil
	}
	m.savedProfileIdx = -1
}

func (m *model) switchClient(target string) {
	spec, ok := manager.FindClient(target)
	if !ok {
		return
	}
	m.mgr.Target = spec.ID
	if home, err := manager.ResolveClientHome(spec.ID); err == nil {
		m.mgr.Home = home
	}
	m.mgr.Preset = spec.DefaultPreset
	_, roles, _ := manager.DefaultRolesForPreset(spec.ID, spec.DefaultPreset)
	m.mgr.RoleModels = roles
	if inst, err := m.mgr.Installed(); err == nil {
		m.installed = inst
	} else {
		m.installed = ""
	}
	m.reloadSavedProfiles()
}

func (m *model) nextClient() {
	clients := manager.Clients()
	cur := m.mgr.Target
	if cur == "" {
		cur = "codex"
	}
	for i, c := range clients {
		if c.ID == cur {
			m.switchClient(clients[(i+1)%len(clients)].ID)
			return
		}
	}
	m.switchClient("codex")
}

func (m *model) prevClient() {
	clients := manager.Clients()
	cur := m.mgr.Target
	if cur == "" {
		cur = "codex"
	}
	for i, c := range clients {
		if c.ID == cur {
			m.switchClient(clients[(i-1+len(clients))%len(clients)].ID)
			return
		}
	}
	m.switchClient("codex")
}

func (m *model) cyclePreset() {
	m.ensureModelState()
	spec, ok := manager.FindClient(m.mgr.Target)
	if !ok || len(spec.Presets) == 0 {
		return
	}
	idx := 0
	for i, p := range spec.Presets {
		if p.ID == m.mgr.Preset {
			idx = (i + 1) % len(spec.Presets)
			break
		}
	}
	chosen := spec.Presets[idx]
	m.mgr.Preset = chosen.ID
	_, roles, _ := manager.DefaultRolesForPreset(spec.ID, chosen.ID)
	m.mgr.RoleModels = roles
	m.savedProfileIdx = -1
}

func (m *model) cycleSavedProfile() {
	if len(m.savedProfiles) == 0 {
		m.reloadSavedProfiles()
	}
	if len(m.savedProfiles) == 0 {
		m.fault = "Todavía no guardaste perfiles propios para este proveedor (usá Guardar perfil)."
		return
	}
	m.fault = ""
	m.savedProfileIdx = (m.savedProfileIdx + 1) % len(m.savedProfiles)
	chosen := m.savedProfiles[m.savedProfileIdx]
	cloned := make(map[string]manager.RoleModel, len(chosen.RoleModels))
	for k, v := range chosen.RoleModels {
		cloned[k] = v
	}
	m.mgr.RoleModels = cloned
	m.mgr.Preset = "custom"
}

func (m *model) cycleRoleModel(delta int) {
	m.ensureModelState()
	spec, ok := manager.FindClient(m.mgr.Target)
	if !ok || len(spec.Models) == 0 {
		return
	}
	roles := manager.Roles()
	if m.roleCursor < 0 || m.roleCursor >= len(roles) {
		return
	}
	roleID := roles[m.roleCursor].ID
	current := m.mgr.RoleModels[roleID]
	spec.Models = m.choicesForRole(spec, roleID)
	idx := 0
	for i, mod := range spec.Models {
		if mod == current.Model {
			idx = (i + delta + len(spec.Models)) % len(spec.Models)
			break
		}
	}
	m.setRoleModel(spec, roleID, spec.Models[idx])
}

func (m *model) cycleRoleEffort() {
	m.ensureModelState()
	spec, ok := manager.FindClient(m.mgr.Target)
	if !ok || len(spec.Efforts) == 0 {
		return
	}
	roles := manager.Roles()
	if m.roleCursor < 0 || m.roleCursor >= len(roles) {
		return
	}
	roleID := roles[m.roleCursor].ID
	current := m.mgr.RoleModels[roleID]
	if m.effortFixed(roleID, current) {
		return
	}
	if m.mgr.Target == "agy" && roleID == "orchestrator" && manager.AGYVariantEffort(current.Model) != "" {
		// Each effort is another exact ID: move to the next one AGY offers.
		variants := m.variantsOf(spec, roleID, current.Model)
		at := slices.Index(spec.Efforts, manager.AGYVariantEffort(current.Model))
		for i := 1; i < len(spec.Efforts); i++ {
			if id := variants[spec.Efforts[(at+i+len(spec.Efforts))%len(spec.Efforts)]]; id != "" {
				m.setRoleModel(spec, roleID, id)
				break
			}
		}
		if m.screen == rolePickerScreen {
			m.openRolePicker()
		}
		return
	}
	idx := 0
	for i, eff := range spec.Efforts {
		if eff == current.Effort {
			idx = (i + 1) % len(spec.Efforts)
			break
		}
	}
	current.Effort = spec.Efforts[idx]
	m.mgr.RoleModels[roleID] = current
	m.mgr.Preset = "custom"
	m.savedProfileIdx = -1
}

func (m *model) openRolePicker() {
	m.ensureModelState()
	roles := manager.Roles()
	if m.roleCursor < 0 || m.roleCursor >= len(roles) {
		return
	}
	spec, _ := manager.FindClient(m.mgr.Target)
	current := m.mgr.RoleModels[roles[m.roleCursor].ID]
	m.pickerChoices = m.choicesForRole(spec, roles[m.roleCursor].ID)
	m.rolePickerModelIdx = 0
	for i, mod := range m.pickerChoices {
		if mod == current.Model {
			m.rolePickerModelIdx = i
			break
		}
	}
	m.screen = rolePickerScreen
}

func (m model) confirmModelsAction() (model, tea.Cmd) {
	if m.wizardReturn {
		if m.wizardConfigs == nil {
			m.wizardConfigs = map[string]wizardClientConfig{}
		}
		m.wizardConfigs[m.mgr.Target] = wizardClientConfig{Preset: m.mgr.Preset, Roles: m.mgr.RoleModels}
		if m.wizardSavedName != nil {
			delete(m.wizardSavedName, m.mgr.Target)
		}
		m.wizardReturn = false
		return m.advanceWizardProvider()
	}
	if m.installed == "" && m.mgr.Source == "" {
		m.initWizard()
		m.wizardSelected = map[string]bool{m.mgr.Target: true}
		m.wizardConfigs[m.mgr.Target] = wizardClientConfig{Preset: m.mgr.Preset, Roles: m.mgr.RoleModels}
		m.wizardProviderIdx = 0
		m.wizardActiveID = m.mgr.Target
		return m.enterInstallConfirm(false)
	}
	applyMgr := m.mgr
	for _, st := range m.statuses {
		if st.Spec.ID == applyMgr.Target && len(st.DisabledSkills) > 0 {
			applyMgr.DisabledSkills = st.DisabledSkills
		}
	}
	m.busyCancelable = false
	m.busyReturnScreen = ""
	m.screen = busy
	m.title = "Aplicando perfil de AI"
	m.progressStep, m.progressTotal = 1, 3
	m.progressLabel = "Guardando perfil de modelos en " + applyMgr.Target + "..."
	m.fault = ""
	m.log = ""
	tr := &progressTracker{ch: make(chan progressEvent, 16)}
	m.activeTracker = tr
	action := "apply-local"
	if m.installed == "" && m.mgr.Source != "" {
		action = "local"
	}
	return m, tea.Batch(
		runSingleActionCmd(applyMgr, action, manager.PrepareOptions{Action: action, ConfigureModels: true}, "Perfil de AI aplicado", tr),
		waitProgressCmd(tr),
		animTickCmd(),
	)
}

func (m model) updateModels(message tea.Msg) (model, tea.Cmd, bool) {
	if m.screen != modelsScreen && m.screen != modelsSaveScreen && m.screen != rolePickerScreen {
		return m, nil, false
	}
	msg, ok := message.(tea.KeyPressMsg)
	if !ok {
		return m, nil, false
	}
	m.ensureModelState()
	key := strings.ToLower(msg.String())

	if m.screen == rolePickerScreen {
		spec, _ := manager.FindClient(m.mgr.Target)
		spec.Models = m.pickerChoices
		roles := manager.Roles()
		roleID := roles[min(m.roleCursor, len(roles)-1)].ID
		applyModelIdx := func(idx int) {
			if idx < 0 || idx >= len(spec.Models) {
				return
			}
			m.setRoleModel(spec, roleID, spec.Models[idx])
		}
		switch key {
		case "ctrl+c":
			return m, tea.Quit, true
		case "esc":
			m.screen = modelsScreen
			return m, nil, true
		case "up", "k":
			m.rolePickerModelIdx = max(0, m.rolePickerModelIdx-1)
			applyModelIdx(m.rolePickerModelIdx)
			return m, nil, true
		case "down", "j":
			if len(spec.Models) > 0 {
				m.rolePickerModelIdx = min(len(spec.Models)-1, m.rolePickerModelIdx+1)
				applyModelIdx(m.rolePickerModelIdx)
			}
			return m, nil, true
		case "left", "right", "h", "l", "e":
			m.cycleRoleEffort()
			return m, nil, true
		case "enter":
			applyModelIdx(m.rolePickerModelIdx)
			m.screen = modelsScreen
			return m, nil, true
		}
		return m, nil, true
	}

	if m.screen == modelsSaveScreen {
		switch key {
		case "ctrl+c":
			return m, tea.Quit, true
		case "esc":
			m.screen = modelsScreen
			m.profileNameInput = ""
			m.fault = ""
			return m, nil, true
		case "backspace":
			if len(m.profileNameInput) > 0 {
				runes := []rune(m.profileNameInput)
				m.profileNameInput = string(runes[:len(runes)-1])
			}
			return m, nil, true
		case "enter":
			name := strings.TrimSpace(m.profileNameInput)
			if err := m.mgr.SaveProfile(m.mgr.Target, name, m.mgr.RoleModels); err != nil {
				m.fault = err.Error()
				return m, nil, true
			}
			m.profileNameInput = ""
			m.fault = ""
			m.reloadSavedProfiles()
			for i, sp := range m.savedProfiles {
				if strings.EqualFold(sp.Name, name) {
					m.savedProfileIdx = i
					break
				}
			}
			m.screen = modelsScreen
			return m, nil, true
		default:
			if len(msg.Text) > 0 {
				m.profileNameInput += msg.Text
			}
			return m, nil, true
		}
	}

	roles := manager.Roles()
	maxRoleCursor := len(roles) + 1 // roles (0..6), Accept/Apply (7), Save custom (8)
	switch key {
	case "ctrl+c":
		return m, tea.Quit, true
	case "esc":
		m.fault = ""
		if m.wizardReturn {
			m.wizardReturn = false
			m.syncWizardProfileCursor()
			m.screen = installProfileScreen
			return m, nil, true
		}
		m.screen = home
		return m, nil, true
	case "tab":
		if m.wizardReturn {
			if m.roleCursor < len(roles) {
				m.roleCursor = len(roles)
			} else {
				m.roleCursor = 0
			}
			return m, nil, true
		}
		m.nextClient()
		return m, nil, true
	case "shift+tab":
		if m.wizardReturn {
			if m.roleCursor < len(roles) {
				m.roleCursor = len(roles)
			} else {
				m.roleCursor = 0
			}
			return m, nil, true
		}
		m.prevClient()
		return m, nil, true
	case "s", "ctrl+s":
		next, cmd := m.confirmModelsAction()
		return next, cmd, true
	case "1":
		if !m.wizardReturn {
			m.switchClient("codex")
		}
		return m, nil, true
	case "2":
		if !m.wizardReturn {
			m.switchClient("claude")
		}
		return m, nil, true
	case "3":
		if !m.wizardReturn {
			m.switchClient("agy")
		}
		return m, nil, true
	case "p":
		m.fault = ""
		m.cyclePreset()
		return m, nil, true
	case "n":
		m.cycleSavedProfile()
		return m, nil, true
	case "g":
		m.fault = ""
		m.profileNameInput = ""
		m.screen = modelsSaveScreen
		return m, nil, true
	case "x":
		if m.savedProfileIdx >= 0 && m.savedProfileIdx < len(m.savedProfiles) {
			name := m.savedProfiles[m.savedProfileIdx].Name
			if err := m.mgr.DeleteSavedProfile(m.mgr.Target, name); err != nil {
				m.fault = err.Error()
			} else {
				m.reloadSavedProfiles()
				m.fault = ""
			}
		}
		return m, nil, true
	case "up", "k":
		m.roleCursor = max(0, m.roleCursor-1)
		return m, nil, true
	case "down", "j":
		m.roleCursor = min(maxRoleCursor, m.roleCursor+1)
		return m, nil, true
	case "right", "l":
		m.cycleRoleModel(1)
		return m, nil, true
	case "left", "h":
		m.cycleRoleModel(-1)
		return m, nil, true
	case "e":
		m.cycleRoleEffort()
		return m, nil, true
	case "enter":
		if m.roleCursor < len(roles) {
			m.openRolePicker()
			return m, nil, true
		}
		if m.roleCursor == len(roles)+1 {
			m.fault = ""
			m.profileNameInput = ""
			m.screen = modelsSaveScreen
			return m, nil, true
		}
		next, cmd := m.confirmModelsAction()
		return next, cmd, true
	}
	return m, nil, true
}

func (m model) crtModels(width int) (string, string) {
	m.ensureModelState()
	spec, _ := manager.FindClient(m.mgr.Target)
	roles := manager.Roles()

	if m.screen == rolePickerScreen {
		roleSpec := roles[min(m.roleCursor, len(roles)-1)]
		cur := m.mgr.RoleModels[roleSpec.ID]
		var b strings.Builder
		if m.wizardReturn {
			ids := m.selectedClientIDs()
			b.WriteString(crtGreen.Render(fmt.Sprintf("Paso 2 de 4 · %s (%d de %d)", spec.Short, min(max(1, len(ids)), m.wizardProviderIdx+1), max(1, len(ids)))) + "\n")
		} else {
			b.WriteString(crtGreen.Render("Perfiles de AI · "+spec.Short) + "\n")
		}
		b.WriteString(crtAmber.Render("Elegir modelo para: "+roleSpec.Name) + "\n")
		if spec.ID == "agy" && roleSpec.ID != "orchestrator" {
			b.WriteString("Niveles de agente de AGY\n")
		} else if m.modelSource != "" {
			b.WriteString("Fuente: " + m.modelSource + "\n")
		}
		if m.effortFixed(roleSpec.ID, cur) {
			b.WriteString("Variante: " + cur.Label + " · esfuerzo definido por AGY\n\n")
		} else {
			b.WriteString("Esfuerzo actual: " + effortTag(cur.Effort) + " (←→ o E para cambiar)\n\n")
		}
		rows := max(3, m.height-16)
		start := max(0, min(m.rolePickerModelIdx-rows/2, len(m.pickerChoices)-rows))
		for i := start; i < min(start+rows, len(m.pickerChoices)); i++ {
			mod := m.pickerChoices[i]
			mark := "( )"
			if mod == cur.Model {
				mark = "(●)"
			}
			row := manager.RoleModel{Model: mod}
			if mod == cur.Model {
				row.Label = cur.Label
			}
			name := m.modelName(spec, roleSpec.ID, row)
			line := mark + " " + name
			if width >= 60 && name != mod {
				line = fmt.Sprintf("%s %-22s  %s", mark, name, mod)
			}
			if i == m.rolePickerModelIdx {
				b.WriteString(crtNeon.Render("› "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
		}
		help := "↑↓ elegir modelo · E / ←→ esfuerzo · Enter aceptar · Esc volver"
		if m.effortFixed(roleSpec.ID, cur) {
			help = "↑↓ elegir variante · Enter aceptar · Esc volver"
		}
		return strings.TrimRight(b.String(), "\n"), help
	}

	if m.screen == modelsSaveScreen {
		var b strings.Builder
		b.WriteString(crtGreen.Render("Guardar perfil propio") + " · " + spec.Short + "\n\n")
		b.WriteString("Escribí un nombre para esta configuración (ej. Trabajo diario):\n\n")
		b.WriteString(crtNeon.Render("> "+m.profileNameInput+"_") + "\n")
		if m.fault != "" {
			b.WriteString("\n" + crtAmber.Render(m.fault))
		}
		return b.String(), "Enter guardar · Esc cancelar"
	}

	var b strings.Builder
	savedNote := ""
	if m.savedProfileIdx >= 0 && m.savedProfileIdx < len(m.savedProfiles) {
		savedNote = " · Perfil: " + m.savedProfiles[m.savedProfileIdx].Name
	} else if len(m.savedProfiles) > 0 {
		savedNote = fmt.Sprintf(" · %d guardados (N)", len(m.savedProfiles))
	}

	if m.wizardReturn {
		ids := m.selectedClientIDs()
		b.WriteString(crtGreen.Render(fmt.Sprintf("Paso 2 de 4 · Personalizar %s (%d de %d)", spec.Name, min(max(1, len(ids)), m.wizardProviderIdx+1), max(1, len(ids)))) + "\n")
		b.WriteString(crtAmber.Render("Preset base: "+m.mgr.Preset) + " · Enter en un rol para elegir modelo\n\n")
	} else if width < 60 {
		b.WriteString(crtGreen.Render("Modelos · "+spec.Short) + " (" + m.mgr.Preset + ")\n")
	} else {
		b.WriteString(crtGreen.Render("Modelos y Presets") + "  " + renderClientTabs(spec.ID) + "\n")
		b.WriteString(crtAmber.Render("Preset: "+m.mgr.Preset+savedNote) + " · P preset · N cargar\n\n")
	}

	if width >= 60 {
		b.WriteString(crtBeige.Render("   ROL               │ MODELO                  │ ESFUERZO") + "\n")
		b.WriteString(crtCaseSide.Render("   ──────────────────┼─────────────────────────┼─────────") + "\n")
	}

	for i, r := range roles {
		rm := m.mgr.RoleModels[r.ID]
		effort := rm.Effort
		name := ansi.Truncate(m.modelName(spec, r.ID, rm), 19, "…")
		if m.effortFixed(r.ID, rm) {
			effort = "variante AGY"
		}
		if width < 60 {
			roleLabel := strings.TrimPrefix(r.ID, "chuli_")
			if len(roleLabel) > 9 {
				roleLabel = roleLabel[:9]
			}
			line := fmt.Sprintf("%-9s %s (%s)", roleLabel, name, effort)
			if i == m.roleCursor {
				b.WriteString(crtNeon.Render("› "+line) + "\n")
			} else {
				b.WriteString("  " + line + "\n")
			}
			continue
		}
		sep := crtCaseSide.Render(" │ ")
		tag := effortTag(effort)
		if i == m.roleCursor {
			row := crtNeon.Render(fmt.Sprintf("▎› %-17s", r.ID)) + sep +
				crtAmber.Render("◀ ") + crtNeon.Render(fmt.Sprintf("%-19s", name)) + crtAmber.Render(" ▶") +
				sep + tag
			b.WriteString(row + "\n")
		} else {
			row := fmt.Sprintf("   %-17s", r.ID) + sep + fmt.Sprintf("  %-19s  ", name) + sep + tag
			b.WriteString(row + "\n")
		}
	}

	acceptLabel := "▶ Aplicar este perfil ahora"
	if m.wizardReturn {
		acceptLabel = "▶ Aceptar equipo de " + spec.Short + " y continuar →"
	}
	saveLabel := "💾 Guardar como perfil propio"
	b.WriteString("\n")
	if m.roleCursor == len(roles) {
		b.WriteString(crtNeon.Render("› "+acceptLabel) + "\n")
	} else {
		b.WriteString("  " + crtAmber.Render(acceptLabel) + "\n")
	}
	if m.roleCursor == len(roles)+1 {
		b.WriteString(crtNeon.Render("› " + saveLabel))
	} else {
		b.WriteString("  " + saveLabel)
	}

	if m.fault != "" {
		b.WriteString("\n\n" + crtAmber.Render(m.fault))
	}
	keys := "↑↓ mover · Enter elegir modelo · S aplicar · ←→ modelo · E esfuerzo · P preset · Esc volver"
	if m.wizardReturn {
		keys = "↑↓ mover · Enter editar · S aceptar · ←→ modelo · E esfuerzo · Esc atrás"
	} else if width < 70 {
		keys = "↑↓ mover · Enter editar · S aplicar\n←→ modelo · E esfuerzo · Esc volver"
	}
	return strings.TrimRight(b.String(), "\n"), keys
}
