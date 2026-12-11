package app

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func testInteractiveShell(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		p, err := exec.LookPath("cmd.exe")
		if err != nil {
			t.Fatalf("cmd.exe not found: %v", err)
		}
		return p
	}
	p, err := exec.LookPath("sh")
	if err != nil {
		t.Fatalf("sh not found: %v", err)
	}
	return p
}

func readPTYAll(p PTYProcess) (<-chan string, <-chan error, *sync.WaitGroup) {
	outCh := make(chan string, 1)
	errCh := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		var buf bytes.Buffer
		tmp := make([]byte, 4096)
		var readErr error
		for {
			n, err := p.Read(tmp)
			if n > 0 {
				buf.Write(tmp[:n])
			}
			if err != nil {
				readErr = err
				break
			}
		}
		outCh <- buf.String()
		errCh <- readErr
	}()
	return outCh, errCh, &wg
}

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)

func stripANSI(s string) string {
	return ansiEscape.ReplaceAllString(s, "")
}

func TestStartPTYInteractiveIOAndNaturalEOF(t *testing.T) {
	sh := testInteractiveShell(t)
	dir := t.TempDir()

	p, err := StartPTY(PTYOptions{
		Binary: sh,
		Dir:    dir,
		Cols:   80,
		Rows:   24,
	})
	if err != nil {
		t.Fatalf("StartPTY(exit 0): %v", err)
	}
	outCh, errCh, wg := readPTYAll(p)
	defer wg.Wait()
	defer p.Close()

	lineEnd := "\n"
	cmdLine := "printf 'CHULI_PTY_OK\\n'; exit 0\n"
	if runtime.GOOS == "windows" {
		lineEnd = "\r\n"
		cmdLine = "echo CHULI_PTY_OK & exit 0" + lineEnd
	}
	if _, err := p.Write([]byte(cmdLine)); err != nil {
		t.Fatalf("Write: %v", err)
	}

	code, err := p.Wait()
	if err != nil {
		t.Fatalf("Wait(exit 0) error = %v", err)
	}
	if code != 0 {
		t.Fatalf("Wait(exit 0) code = %d, want 0", code)
	}

	// Natural EOF must arrive WITHOUT calling p.Close() first.
	var out string
	var readErr error
	select {
	case out = <-outCh:
		readErr = <-errCh
	case <-time.After(3 * time.Second):
		t.Fatal("Read hung after child exit without Close(): expected natural EOF")
	}
	if !errors.Is(readErr, io.EOF) {
		t.Fatalf("Read terminal err = %v, want io.EOF", readErr)
	}
	if !strings.Contains(out, "CHULI_PTY_OK") {
		t.Fatalf("PTY output did not contain CHULI_PTY_OK:\n%s", out)
	}

	// Exit code 7 check.
	p7, err := StartPTY(PTYOptions{
		Binary: sh,
		Dir:    dir,
		Cols:   80,
		Rows:   24,
	})
	if err != nil {
		t.Fatalf("StartPTY(exit 7): %v", err)
	}
	outCh7, errCh7, wg7 := readPTYAll(p7)
	defer wg7.Wait()
	defer p7.Close()

	if _, err := p7.Write([]byte("exit 7" + lineEnd)); err != nil {
		t.Fatalf("Write exit 7: %v", err)
	}
	code7, err := p7.Wait()
	if err != nil {
		t.Fatalf("Wait(exit 7) error = %v", err)
	}
	if code7 != 7 {
		t.Fatalf("Wait(exit 7) code = %d, want 7", code7)
	}
	<-outCh7
	<-errCh7
}

func TestStartPTYObservableResizeAndEnv(t *testing.T) {
	sh := testInteractiveShell(t)
	dir := t.TempDir()

	// Bad Env values rejected before launching.
	for _, badEnv := range [][]string{{"BAD\x00KEY=val"}, {"KEY=val\x00"}, {"=val"}} {
		if p, err := StartPTY(PTYOptions{Binary: sh, Dir: dir, Cols: 80, Rows: 24, Env: badEnv}); err == nil {
			_ = p.Close()
			t.Fatalf("expected error for invalid Env %q", badEnv)
		}
	}

	// Check case-insensitive merge on Windows (overriding mixed-case Term) and TERM default + non-ASCII UTF-8.
	t.Setenv("Term", "dumb")
	p, err := StartPTY(PTYOptions{
		Binary: sh,
		Dir:    dir,
		Cols:   80,
		Rows:   24,
		Env:    []string{"TERM=xterm-256color", "CHULI_UTF8=hola_á_ñ"},
	})
	if err != nil {
		t.Fatalf("StartPTY(resize+env): %v", err)
	}
	outCh, errCh, wg := readPTYAll(p)
	defer wg.Wait()
	defer p.Close()

	if err := p.Resize(105, 33); err != nil {
		t.Fatalf("Resize(105, 33): %v", err)
	}
	time.Sleep(150 * time.Millisecond)

	var script string
	if runtime.GOOS == "windows" {
		ps := "powershell"
		if pw, err := exec.LookPath("pwsh"); err == nil {
			ps = pw
		}
		// Query actual console window size inside ConPTY + env vars, then exit.
		script = fmt.Sprintf(`"%s" -NoProfile -NonInteractive -Command "Write-Output ('SIZE=' + [Console]::WindowWidth + 'x' + [Console]::WindowHeight); Write-Output ('TERM=' + $env:TERM); Write-Output ('UTF8=' + $env:CHULI_UTF8)" & exit 0`+"\r\n", filepath.Base(ps))
	} else {
		script = "printf 'SIZE='; stty size; printf 'TERM=%s\\nUTF8=%s\\n' \"$TERM\" \"$CHULI_UTF8\"; exit 0\n"
	}
	if _, err := p.Write([]byte(script)); err != nil {
		t.Fatalf("Write resize+env probe: %v", err)
	}
	if code, err := p.Wait(); err != nil || code != 0 {
		t.Fatalf("Wait resize+env = (%d, %v)", code, err)
	}

	var out string
	select {
	case out = <-outCh:
		<-errCh
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting resize+env output")
	}
	clean := stripANSI(out)
	if runtime.GOOS == "windows" {
		if !strings.Contains(clean, "SIZE=105x33") {
			t.Fatalf("Windows Resize(105,33) not observed in child:\n%s", clean)
		}
	} else if !strings.Contains(clean, "SIZE=33 105") {
		t.Fatalf("Unix Resize(105,33) not observed in child:\n%s", clean)
	}
	if !strings.Contains(clean, "TERM=xterm-256color") {
		t.Fatalf("TERM override failed:\n%s", clean)
	}
	if !strings.Contains(clean, "UTF8=hola_á_ñ") {
		t.Fatalf("non-ASCII env failed:\n%s", clean)
	}

	// Default TERM=xterm-256color when unset in parent environment.
	t.Setenv("TERM", "")
	t.Setenv("Term", "")
	if merged := mergePTYEnv(nil); !containsEnv(merged, "TERM=xterm-256color") {
		t.Fatalf("mergePTYEnv(nil) missing default TERM=xterm-256color")
	}
	if runtime.GOOS == "windows" {
		t.Setenv("MixedCaseVar", "old")
		merged := mergePTYEnv([]string{"MIXEDCASEVAR=new"})
		count := 0
		for _, e := range merged {
			k, v, _ := strings.Cut(e, "=")
			if strings.EqualFold(k, "MixedCaseVar") {
				count++
				if v != "new" {
					t.Fatalf("MixedCaseVar value = %q, want new", v)
				}
			}
		}
		if count != 1 {
			t.Fatalf("MixedCaseVar duplicated (%d entries)", count)
		}
	}
}

func containsEnv(env []string, target string) bool {
	for _, e := range env {
		if e == target {
			return true
		}
	}
	return false
}

func TestStartPTYValidationStopCloseAndConcurrency(t *testing.T) {
	sh := testInteractiveShell(t)
	dir := t.TempDir()

	badOpts := []PTYOptions{
		{Binary: "", Dir: dir, Cols: 80, Rows: 24},
		{Binary: sh, Dir: filepath.Join(dir, "missing"), Cols: 80, Rows: 24},
		{Binary: sh, Dir: dir, Cols: 0, Rows: 24},
		{Binary: sh, Dir: dir, Cols: -5, Rows: 24},
		{Binary: sh, Dir: dir, Cols: 80, Rows: 0},
		{Binary: sh, Dir: dir, Cols: 80, Rows: -1},
		{Binary: sh, Dir: dir, Cols: 32768, Rows: 24},
		{Binary: sh, Dir: dir, Cols: 80, Rows: 32768},
	}
	for i, opts := range badOpts {
		if p, err := StartPTY(opts); err == nil {
			_ = p.Stop(100 * time.Millisecond)
			_ = p.Close()
			t.Errorf("case %d (%+v): expected error, got nil", i, opts)
		}
	}

	p, err := StartPTY(PTYOptions{
		Binary: sh,
		Dir:    dir,
		Cols:   80,
		Rows:   24,
	})
	if err != nil {
		t.Fatalf("StartPTY sleeper: %v", err)
	}
	outCh, errCh, wg := readPTYAll(p)
	defer wg.Wait()
	defer p.Close()

	for _, sz := range [][2]int{{0, 24}, {-2, 24}, {80, 0}, {80, -1}, {32768, 24}, {80, 32768}} {
		if err := p.Resize(sz[0], sz[1]); err == nil {
			t.Errorf("expected error on Resize(%d, %d)", sz[0], sz[1])
		}
	}

	sleepCmd := "sleep 30\n"
	if runtime.GOOS == "windows" {
		sleepCmd = "ping -n 30 127.0.0.1 > NUL\r\n"
	}
	if _, err := p.Write([]byte(sleepCmd)); err != nil {
		t.Fatalf("Write sleep: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	// Concurrent Stop/Close/Wait must not race, panic or hang.
	start := time.Now()
	var conc sync.WaitGroup
	for range 4 {
		conc.Add(1)
		go func() {
			defer conc.Done()
			_ = p.Stop(250 * time.Millisecond)
		}()
		conc.Add(1)
		go func() {
			defer conc.Done()
			_ = p.Close()
		}()
		conc.Add(1)
		go func() {
			defer conc.Done()
			_, _ = p.Wait()
		}()
	}
	conc.Wait()
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("concurrent Stop/Close/Wait took too long: %v", elapsed)
	}
	<-outCh
	<-errCh

	// Post-Close calls must fail cleanly (or EOF on Read) without panics or UAF.
	buf := make([]byte, 16)
	if _, rerr := p.Read(buf); rerr == nil {
		t.Error("expected non-nil error/EOF on Read after Close")
	}
	if _, werr := p.Write([]byte("hi")); werr == nil {
		t.Error("expected error on Write after Close")
	}
	if rszErr := p.Resize(80, 24); rszErr == nil {
		t.Error("expected error on Resize after Close")
	}

	// Direct Close() on a live sleeping process must stop it cleanly too (no orphan hang).
	pDirect, err := StartPTY(PTYOptions{Binary: sh, Dir: dir, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatalf("StartPTY direct close: %v", err)
	}
	outDirect, errDirect, wgDirect := readPTYAll(pDirect)
	if _, err := pDirect.Write([]byte(sleepCmd)); err != nil {
		t.Fatalf("Write sleep direct: %v", err)
	}
	time.Sleep(150 * time.Millisecond)
	closeStart := time.Now()
	if err := pDirect.Close(); err != nil {
		t.Fatalf("direct Close(): %v", err)
	}
	doneWait := make(chan struct{})
	go func() {
		_, _ = pDirect.Wait()
		close(doneWait)
	}()
	select {
	case <-doneWait:
	case <-time.After(5 * time.Second):
		t.Fatal("Wait hung after direct Close()")
	}
	if time.Since(closeStart) > 5*time.Second {
		t.Fatalf("direct Close took too long")
	}
	<-outDirect
	<-errDirect
	wgDirect.Wait()
}
