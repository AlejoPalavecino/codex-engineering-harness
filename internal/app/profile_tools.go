package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/AlejoPalavecino/codex-engineering-harness/v3/internal/integrations"
)

const (
	// notMCP is a catalog browser with its own installer, not an MCP server.
	notMCP = "egolite"

	toolsTimeout  = 30 * time.Second
	maxSkillFiles = 500
	maxSkillBytes = 20 << 20
)

// Connection is an MCP server of Chuli's reviewed catalog in one client.
type Connection struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Purpose      string `json:"purpose"`
	GuideURL     string `json:"guideURL"`
	Instructions string `json:"instructions"`
	// State is none, managed (added by Chuli, and only then removable) or external.
	State string `json:"state"`
	// TokenEnv is the variable the server reads its key from; TokenSet says
	// whether this app sees it. Its value is never read into an answer.
	TokenEnv string `json:"tokenEnv"`
	TokenSet bool   `json:"tokenSet"`
	Error    string `json:"error"`
}

// OtherServer is a configured server outside the catalog. Where is its host or
// program: arguments and URL paths may carry keys.
type OtherServer struct {
	ID    string `json:"id"`
	Where string `json:"where"`
}

// SkillEntry is one skill of the client.
type SkillEntry struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Own         bool   `json:"own"`
	Enabled     bool   `json:"enabled"`
}

// ToolsView is what a client can use. Each half fails on its own.
type ToolsView struct {
	Connections      []Connection  `json:"connections"`
	Others           []OtherServer `json:"others"`
	ConnectionsError string        `json:"connectionsError"`
	Skills           []SkillEntry  `json:"skills"`
	SkillsError      string        `json:"skillsError"`
}

// ToolPlan is a reviewed change waiting for confirmation.
type ToolPlan struct {
	Token   string `json:"token"`
	Client  string `json:"client"`
	Title   string `json:"title"`
	Preview string `json:"preview"`
}

type pendingTool struct {
	client  string
	created time.Time
	run     func(context.Context) (string, error)
}

// Tools reads a client's MCP connections and skills.
func (s *Profiles) Tools(ctx context.Context, client string) (ToolsView, error) {
	m, err := s.manager(client)
	if err != nil {
		return ToolsView{}, err
	}
	ctx, cancel := s.readOnly(ctx, toolsTimeout)
	defer cancel()
	v := ToolsView{Connections: []Connection{}, Others: []OtherServer{}, Skills: []SkillEntry{}}

	svc := integrations.Service{Home: m.Home, Client: client}
	servers, err := svc.ListConfigured(ctx)
	if err != nil {
		v.ConnectionsError = err.Error()
	} else {
		v.Connections = connections(ctx, svc)
		for _, srv := range servers {
			if _, known := integrations.Find(srv.ID); !known || srv.ID == notMCP {
				v.Others = append(v.Others, OtherServer{ID: serverName(srv.ID), Where: serverPlace(srv)})
			}
		}
	}
	skills, err := m.ListSkills()
	if err != nil {
		v.SkillsError = err.Error()
	}
	// Without a profile installed none of them is Chuli's, whatever the scan says.
	installed, _ := m.Installed()
	for _, sk := range skills {
		v.Skills = append(v.Skills, SkillEntry{Name: sk.Name, Description: sk.Description, Own: sk.Source == "custom" || installed == "", Enabled: sk.Enabled})
	}
	return v, nil
}

// connections inspects the catalog. Each look runs Python, so they go together.
func connections(ctx context.Context, svc integrations.Service) []Connection {
	var out []Connection
	for _, i := range integrations.Catalog() {
		if i.ID == notMCP {
			continue
		}
		_, set := os.LookupEnv(i.TokenEnv)
		out = append(out, Connection{ID: i.ID, Name: i.Name, Purpose: i.Purpose, GuideURL: i.GuideURL, Instructions: i.Instructions, State: "none", TokenEnv: i.TokenEnv, TokenSet: i.TokenEnv != "" && set})
	}
	var wg sync.WaitGroup
	for i := range out {
		wg.Add(1)
		go func(c *Connection) {
			defer wg.Done()
			st, err := svc.Inspect(ctx, c.ID)
			switch {
			case err != nil:
				c.Error = err.Error()
			case st.Managed:
				c.State = "managed"
			case st.Exists:
				c.State = "external"
			}
		}(&out[i])
	}
	wg.Wait()
	return out
}

// plainName is a word that cannot carry an address or an assignment.
var plainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// serverPlace names the host or program only when it is certain that it is
// one. Some people write the whole line as the command, keys included.
func serverPlace(srv integrations.ConfiguredServer) string {
	if srv.Transport == "http" {
		if u, err := url.Parse(srv.Target); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
		return "servidor remoto"
	}
	if plainName.MatchString(srv.Command) {
		return srv.Command
	}
	if filepath.IsAbs(srv.Command) && !strings.HasPrefix(filepath.ToSlash(srv.Command), "//") {
		if info, err := os.Stat(srv.Command); err == nil && info.Mode().IsRegular() {
			return filepath.Base(srv.Command)
		}
	}
	return "programa local"
}

// serverName hides a name that looks like an address.
func serverName(id string) string {
	if strings.ContainsAny(id, "/?=@") {
		return "(nombre con una dirección, no se muestra)"
	}
	return id
}

// PrepareConnection plans adding (configure) or removing (undo) a connection
// of the catalog, with the Manager's own rules: an existing one is kept and
// only an intact one added by Chuli can be removed.
func (s *Profiles) PrepareConnection(ctx context.Context, client, id, action string) (ToolPlan, error) {
	m, err := s.manager(client)
	if err != nil {
		return ToolPlan{}, err
	}
	item, ok := integrations.Find(id)
	if !ok {
		return ToolPlan{}, errors.New("integración desconocida")
	}
	ctx, cancel := s.readOnly(ctx, toolsTimeout)
	defer cancel()
	svc := integrations.Service{Home: m.Home, Client: client}
	plan, err := svc.Prepare(ctx, id, action)
	if err != nil {
		return ToolPlan{}, err
	}
	title := "Conectar " + item.Name
	if action == "undo" {
		title = "Desconectar " + item.Name
	}
	return s.pendTool(client, title, plan.Preview, func(ctx context.Context) (string, error) { return svc.Apply(ctx, plan) })
}

// PrepareSkill plans copying a skill folder into the client. The confirmation
// is only valid for the files reviewed here.
func (s *Profiles) PrepareSkill(ctx context.Context, client, folder string) (ToolPlan, error) {
	m, err := s.manager(client)
	if err != nil {
		return ToolPlan{}, err
	}
	folder = filepath.Clean(folder)
	skill, err := m.CheckCustomSkill(folder)
	if err != nil {
		return ToolPlan{}, err
	}
	seen, err := readSkillFolder(folder)
	if err != nil {
		return ToolPlan{}, err
	}
	preview := fmt.Sprintf("Skill: %s\nDesde: %s\nHacia: %s\n%d archivos, %d KB:\n%s\n\nUna skill son instrucciones, y a veces programas, que el agente va a seguir. Agregala sólo si confiás en quien la hizo.",
		skill.Name, folder, skill.Path, len(seen.files), (seen.bytes+1023)/1024, "  "+strings.Join(seen.files, "\n  "))
	return s.pendTool(client, "Agregar la skill "+skill.Name, preview, func(context.Context) (string, error) {
		now, err := readSkillFolder(folder)
		if err != nil {
			return "", err
		}
		if now.hash != seen.hash {
			return "", errors.New("la carpeta cambió después de revisarla; elegila de nuevo")
		}
		info, err := m.AddCustomSkill(folder)
		if err != nil {
			return "", err
		}
		// The folder was read again to copy it: what arrived must be what was
		// reviewed. The copy is new and ours, so it can go.
		if got, err := readSkillFolder(info.Path); err != nil || got.hash != seen.hash {
			if err := os.RemoveAll(info.Path); err != nil {
				return "", fmt.Errorf("la carpeta cambió mientras se copiaba y quedó una copia incompleta en %s; borrala antes de usarla", info.Path)
			}
			return "", errors.New("la carpeta cambió mientras se copiaba; no se agregó")
		}
		return "Skill agregada: " + info.Name + "\nEn: " + info.Path, nil
	})
}

type skillFolder struct {
	files []string
	bytes int64
	hash  string
}

// readSkillFolder lists and hashes a folder, refusing links and anything too
// large to be a skill: a wrong choice must not read a whole disk.
func readSkillFolder(folder string) (skillFolder, error) {
	var out skillFolder
	if info, err := os.Lstat(filepath.Join(folder, "SKILL.md")); err != nil || !info.Mode().IsRegular() {
		return out, errors.New("la carpeta elegida no tiene un archivo SKILL.md")
	}
	h := sha256.New()
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return errors.New("la skill tiene enlaces o archivos especiales; no se admite")
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out.bytes += info.Size()
		if len(out.files) >= maxSkillFiles || out.bytes > maxSkillBytes {
			return fmt.Errorf("la carpeta supera %d archivos o %d MB; elegí sólo la carpeta de la skill", maxSkillFiles, maxSkillBytes>>20)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		out.files = append(out.files, filepath.ToSlash(rel))
		sum := sha256.Sum256(data)
		fmt.Fprintf(h, "%q %x\n", filepath.ToSlash(rel), sum)
		return nil
	})
	out.hash = hex.EncodeToString(h.Sum(nil))
	return out, err
}

// pendTool stores a reviewed change; a new one replaces the client's previous.
func (s *Profiles) pendTool(client, title, preview string, run func(context.Context) (string, error)) (ToolPlan, error) {
	token, err := newToken()
	if err != nil {
		return ToolPlan{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for t, p := range s.tools {
		if p.client == client {
			delete(s.tools, t)
		}
	}
	s.tools[token] = &pendingTool{client: client, created: s.now(), run: run}
	return ToolPlan{Token: token, Client: client, Title: title, Preview: preview}, nil
}

// ApplyTool runs a plan of PrepareConnection or PrepareSkill, once. It shares
// the lock of the installer: both write the client's configuration.
func (s *Profiles) ApplyTool(ctx context.Context, token string) (string, error) {
	if !s.busy.TryLock() {
		return "", errBusy
	}
	defer s.busy.Unlock()
	s.mu.Lock()
	p, ok := s.tools[token]
	delete(s.tools, token)
	s.mu.Unlock()
	if !ok || token == "" {
		return "", errors.New("no hay un plan revisado para confirmar; prepará la acción de nuevo")
	}
	if s.now().Sub(p.created) > planTTL {
		return "", errors.New("el plan venció sin confirmarse; prepará la acción de nuevo")
	}
	return p.run(context.WithoutCancel(ctx))
}
