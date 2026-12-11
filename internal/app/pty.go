package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"
)

// PTYOptions configures an interactive process attached to a pseudo-terminal
// (v3.2 REQ-003).
type PTYOptions struct {
	Binary string
	Args   []string
	Dir    string
	Env    []string
	Cols   int
	Rows   int
}

// PTYProcess represents a running interactive process attached to a PTY.
// Wait, Stop and Close are safe to call concurrently or repeatedly.
type PTYProcess interface {
	io.ReadWriteCloser
	Resize(cols, rows int) error
	Wait() (int, error)
	Stop(grace time.Duration) error
}

// StartPTY validates opts and launches opts.Binary inside a platform PTY
// without requiring cgo.
func StartPTY(opts PTYOptions) (PTYProcess, error) {
	if err := validatePTYOptions(opts); err != nil {
		return nil, err
	}
	return startPlatformPTY(opts)
}

func validatePTYOptions(opts PTYOptions) error {
	if strings.TrimSpace(opts.Binary) == "" {
		return errors.New("falta el ejecutable para iniciar el PTY")
	}
	if err := validatePTYSize(opts.Cols, opts.Rows); err != nil {
		return err
	}
	if strings.TrimSpace(opts.Dir) == "" || !isDir(opts.Dir) {
		return fmt.Errorf("la carpeta de trabajo no existe: %q", opts.Dir)
	}
	for _, entry := range opts.Env {
		if strings.IndexByte(entry, 0) >= 0 {
			return errors.New("variable de entorno inválida: contiene byte nulo")
		}
		k, _, ok := strings.Cut(entry, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return fmt.Errorf("variable de entorno inválida: %q", entry)
		}
	}
	return nil
}

func validatePTYSize(cols, rows int) error {
	if cols <= 0 || rows <= 0 || cols > 32767 || rows > 32767 {
		return fmt.Errorf("dimensiones de terminal inválidas: %dx%d", cols, rows)
	}
	return nil
}

// mergePTYEnv starts from os.Environ(), ensures TERM=xterm-256color when unset,
// and applies any caller overrides. On Windows keys are matched and sorted
// case-insensitively as required by CreateProcess; on Unix keys remain case-sensitive.
func mergePTYEnv(overrides []string) []string {
	return mergePTYEnvForOS(os.Environ(), overrides, runtime.GOOS)
}

func mergePTYEnvForOS(base, overrides []string, goos string) []string {
	norm := func(k string) string {
		if goos == "windows" {
			return strings.ToUpper(k)
		}
		return k
	}
	byKey := make(map[string]string, len(base)+len(overrides)+1)
	for _, entry := range base {
		if strings.IndexByte(entry, 0) >= 0 {
			continue
		}
		k, v, ok := strings.Cut(entry, "=")
		if !ok || k == "" {
			continue
		}
		byKey[norm(k)] = k + "=" + v
	}
	termKey := norm("TERM")
	if cur, ok := byKey[termKey]; !ok {
		byKey[termKey] = "TERM=xterm-256color"
	} else if _, tv, _ := strings.Cut(cur, "="); strings.TrimSpace(tv) == "" {
		byKey[termKey] = "TERM=xterm-256color"
	}
	for _, entry := range overrides {
		if strings.IndexByte(entry, 0) >= 0 {
			continue
		}
		k, _, ok := strings.Cut(entry, "=")
		if !ok || k == "" {
			continue
		}
		byKey[norm(k)] = entry
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		out = append(out, byKey[k])
	}
	return out
}
