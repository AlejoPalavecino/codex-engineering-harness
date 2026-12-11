//go:build windows

package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procUpdateProcThreadAttribute = windows.NewLazySystemDLL("kernel32.dll").NewProc("UpdateProcThreadAttribute")

type windowsPTY struct {
	inFile  *os.File
	outFile *os.File

	hpcMu sync.Mutex
	hpc   windows.Handle

	procMu     sync.Mutex
	procHandle windows.Handle
	pid        int

	done     chan struct{}
	exitCode int
	exitErr  error

	stopOnce sync.Once
	stopErr  error

	closed    atomic.Bool
	closeOnce sync.Once
	closeErr  error
}

func startPlatformPTY(opts PTYOptions) (PTYProcess, error) {
	var ptyIn, cmdIn, cmdOut, ptyOut windows.Handle
	if err := windows.CreatePipe(&ptyIn, &cmdIn, nil, 0); err != nil {
		return nil, fmt.Errorf("no se pudo crear el pipe de entrada: %w", err)
	}
	if err := windows.CreatePipe(&cmdOut, &ptyOut, nil, 0); err != nil {
		_ = windows.CloseHandle(ptyIn)
		_ = windows.CloseHandle(cmdIn)
		return nil, fmt.Errorf("no se pudo crear el pipe de salida: %w", err)
	}

	size := windows.Coord{X: int16(opts.Cols), Y: int16(opts.Rows)}
	var hpc windows.Handle
	if err := windows.CreatePseudoConsole(size, ptyIn, ptyOut, 0, &hpc); err != nil {
		_ = windows.CloseHandle(ptyIn)
		_ = windows.CloseHandle(cmdIn)
		_ = windows.CloseHandle(cmdOut)
		_ = windows.CloseHandle(ptyOut)
		return nil, fmt.Errorf("no se pudo crear ConPTY: %w", err)
	}
	// Close the pseudo-console's ends in the parent immediately so Read hits EOF when ConPTY exits.
	_ = windows.CloseHandle(ptyIn)
	_ = windows.CloseHandle(ptyOut)

	pi, err := createConPTYProcess(hpc, opts)
	if err != nil {
		windows.ClosePseudoConsole(hpc)
		_ = windows.CloseHandle(cmdIn)
		_ = windows.CloseHandle(cmdOut)
		return nil, err
	}
	_ = windows.CloseHandle(pi.Thread)

	p := &windowsPTY{
		inFile:     os.NewFile(uintptr(cmdIn), "conpty-in"),
		outFile:    os.NewFile(uintptr(cmdOut), "conpty-out"),
		hpc:        hpc,
		procHandle: pi.Process,
		pid:        int(pi.ProcessId),
		done:       make(chan struct{}),
	}
	go p.waitLoop()
	return p, nil
}

func createConPTYProcess(hpc windows.Handle, opts PTYOptions) (windows.ProcessInformation, error) {
	var zero windows.ProcessInformation

	attrList, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return zero, fmt.Errorf("no se pudo asignar lista de atributos ConPTY: %w", err)
	}
	defer attrList.Delete()

	ret, _, callErr := procUpdateProcThreadAttribute.Call(
		uintptr(unsafe.Pointer(attrList.List())),
		0,
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
		uintptr(hpc),
		unsafe.Sizeof(hpc),
		0,
		0,
	)
	if ret == 0 {
		return zero, fmt.Errorf("no se pudo asociar ConPTY al proceso: %w", callErr)
	}

	cmdLine, err := windows.UTF16PtrFromString(buildWindowsCommandLine(opts.Binary, opts.Args))
	if err != nil {
		return zero, err
	}
	workDir, err := windows.UTF16PtrFromString(opts.Dir)
	if err != nil {
		return zero, err
	}
	envBlock, err := utf16EnvBlock(mergePTYEnv(opts.Env))
	if err != nil {
		return zero, err
	}

	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags |= windows.STARTF_USESTDHANDLES
	si.ProcThreadAttributeList = attrList.List()

	var pi windows.ProcessInformation
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT | windows.CREATE_UNICODE_ENVIRONMENT)
	err = windows.CreateProcess(
		nil,
		cmdLine,
		nil,
		nil,
		false,
		flags,
		&envBlock[0],
		workDir,
		&si.StartupInfo,
		&pi,
	)
	runtime.KeepAlive(envBlock)
	runtime.KeepAlive(attrList)
	if err != nil {
		return zero, fmt.Errorf("no se pudo iniciar el proceso en ConPTY: %w", err)
	}
	return pi, nil
}

func utf16EnvBlock(env []string) ([]uint16, error) {
	var block []uint16
	for _, entry := range env {
		u, err := windows.UTF16FromString(entry)
		if err != nil {
			return nil, fmt.Errorf("variable de entorno inválida: %w", err)
		}
		block = append(block, u...)
	}
	if len(block) == 0 {
		block = append(block, 0)
	}
	block = append(block, 0)
	return block, nil
}

func buildWindowsCommandLine(binary string, args []string) string {
	parts := make([]string, 0, 1+len(args))
	parts = append(parts, syscall.EscapeArg(binary))
	for _, a := range args {
		parts = append(parts, syscall.EscapeArg(a))
	}
	return strings.Join(parts, " ")
}

func (p *windowsPTY) waitLoop() {
	p.procMu.Lock()
	h := p.procHandle
	p.procMu.Unlock()

	if h != 0 {
		if _, err := windows.WaitForSingleObject(h, windows.INFINITE); err != nil {
			p.exitCode = -1
			p.exitErr = err
		} else {
			var code uint32
			if err := windows.GetExitCodeProcess(h, &code); err != nil {
				p.exitCode = -1
				p.exitErr = err
			} else {
				p.exitCode = int(code)
			}
		}
	}

	p.procMu.Lock()
	if p.procHandle != 0 {
		_ = windows.CloseHandle(p.procHandle)
		p.procHandle = 0
	}
	p.procMu.Unlock()

	// Closing the pseudo console drains remaining buffered output to outFile
	// and produces natural EOF on Read() without closing outFile early.
	p.closeHPC()
	close(p.done)
}

func (p *windowsPTY) closeHPC() {
	p.hpcMu.Lock()
	defer p.hpcMu.Unlock()
	if p.hpc != 0 {
		windows.ClosePseudoConsole(p.hpc)
		p.hpc = 0
	}
}

func (p *windowsPTY) Read(b []byte) (int, error) {
	n, err := p.outFile.Read(b)
	if n == 0 && err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, fs.ErrClosed) || errors.Is(err, windows.ERROR_BROKEN_PIPE) || errors.Is(err, windows.ERROR_NO_DATA) {
			return 0, io.EOF
		}
	}
	return n, err
}

func (p *windowsPTY) Write(b []byte) (int, error) {
	if p.closed.Load() {
		return 0, fs.ErrClosed
	}
	return p.inFile.Write(b)
}

func (p *windowsPTY) Resize(cols, rows int) error {
	if err := validatePTYSize(cols, rows); err != nil {
		return err
	}
	if p.closed.Load() {
		return errors.New("el PTY ya está cerrado")
	}
	p.hpcMu.Lock()
	defer p.hpcMu.Unlock()
	if p.hpc == 0 {
		return errors.New("el PTY ya terminó")
	}
	return windows.ResizePseudoConsole(p.hpc, windows.Coord{X: int16(cols), Y: int16(rows)})
}

func (p *windowsPTY) Wait() (int, error) {
	<-p.done
	return p.exitCode, p.exitErr
}

func (p *windowsPTY) Stop(grace time.Duration) error {
	p.stopOnce.Do(func() {
		p.stopErr = p.stop(grace)
	})
	return p.stopErr
}

func (p *windowsPTY) stop(grace time.Duration) error {
	select {
	case <-p.done:
		return nil
	default:
	}

	// Send Ctrl+C asynchronously so a full input pipe never blocks Stop.
	if !p.closed.Load() {
		go func() { _, _ = p.inFile.Write([]byte{3}) }()
	}
	if grace <= 0 {
		grace = 300 * time.Millisecond
	}
	select {
	case <-p.done:
		return nil
	case <-time.After(grace):
	}

	p.killProcessTree()
	select {
	case <-p.done:
		return nil
	case <-time.After(2 * time.Second):
		return fmt.Errorf("el proceso PTY (PID %d) no terminó tras detenerlo", p.pid)
	}
}

func (p *windowsPTY) Close() error {
	p.closeOnce.Do(func() {
		stopErr := p.Stop(300 * time.Millisecond)
		p.closed.Store(true)
		p.closeHPC()
		errIn := p.inFile.Close()
		errOut := p.outFile.Close()
		if errIn != nil && errors.Is(errIn, fs.ErrClosed) {
			errIn = nil
		}
		if errOut != nil && errors.Is(errOut, fs.ErrClosed) {
			errOut = nil
		}
		p.closeErr = errors.Join(stopErr, errIn, errOut)
	})
	return p.closeErr
}

func (p *windowsPTY) killProcessTree() {
	if p.pid > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		tk := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(p.pid))
		hideConsole(tk)
		_ = tk.Run()
	}
	p.procMu.Lock()
	h := p.procHandle
	if h != 0 {
		_ = windows.TerminateProcess(h, 1)
	}
	p.procMu.Unlock()
}
