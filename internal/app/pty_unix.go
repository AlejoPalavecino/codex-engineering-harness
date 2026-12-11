//go:build !windows

package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
)

type unixPTY struct {
	cmd  *exec.Cmd
	ptmx *os.File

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
	cmd := exec.Command(opts.Binary, opts.Args...)
	cmd.Dir = opts.Dir
	cmd.Env = mergePTYEnv(opts.Env)

	ptmx, tty, err := pty.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tty.Close() }()

	// Size via SyscallConn before Start so ptmx never leaves non-blocking netpoll mode.
	if err := setUnixPTYSize(ptmx, opts.Cols, opts.Rows); err != nil {
		_ = ptmx.Close()
		return nil, err
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: true,
	}
	if err := cmd.Start(); err != nil {
		_ = ptmx.Close()
		return nil, err
	}

	p := &unixPTY{
		cmd:  cmd,
		ptmx: ptmx,
		done: make(chan struct{}),
	}
	go func() {
		err := cmd.Wait()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				p.exitCode = exitErr.ExitCode()
			} else {
				p.exitCode = -1
				p.exitErr = err
			}
		}
		close(p.done)
	}()
	return p, nil
}

func (p *unixPTY) Read(b []byte) (int, error) {
	n, err := p.ptmx.Read(b)
	if n == 0 && err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, fs.ErrClosed) || errors.Is(err, syscall.EIO) {
			return 0, io.EOF
		}
	}
	return n, err
}

func (p *unixPTY) Write(b []byte) (int, error) {
	if p.closed.Load() {
		return 0, fs.ErrClosed
	}
	return p.ptmx.Write(b)
}

func (p *unixPTY) Resize(cols, rows int) error {
	if err := validatePTYSize(cols, rows); err != nil {
		return err
	}
	if p.closed.Load() {
		return errors.New("el PTY ya está cerrado")
	}
	return setUnixPTYSize(p.ptmx, cols, rows)
}

func setUnixPTYSize(ptmx *os.File, cols, rows int) error {
	sc, err := ptmx.SyscallConn()
	if err != nil {
		return err
	}
	var ioctlErr error
	if err := sc.Control(func(fd uintptr) {
		ioctlErr = unix.IoctlSetWinsize(int(fd), unix.TIOCSWINSZ, &unix.Winsize{
			Row: uint16(rows),
			Col: uint16(cols),
		})
	}); err != nil {
		return err
	}
	return ioctlErr
}

func (p *unixPTY) Wait() (int, error) {
	<-p.done
	return p.exitCode, p.exitErr
}

func (p *unixPTY) Stop(grace time.Duration) error {
	p.stopOnce.Do(func() {
		p.stopErr = p.stop(grace)
	})
	return p.stopErr
}

func (p *unixPTY) stop(grace time.Duration) error {
	select {
	case <-p.done:
		return nil
	default:
	}

	if p.cmd.Process != nil && p.cmd.Process.Pid > 0 {
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGTERM)
	}
	if grace <= 0 {
		grace = 300 * time.Millisecond
	}
	select {
	case <-p.done:
		return nil
	case <-time.After(grace):
	}

	select {
	case <-p.done:
		return nil
	default:
	}
	if p.cmd.Process != nil && p.cmd.Process.Pid > 0 {
		_ = syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
	}
	select {
	case <-p.done:
		return nil
	case <-time.After(2 * time.Second):
		pid := 0
		if p.cmd.Process != nil {
			pid = p.cmd.Process.Pid
		}
		return fmt.Errorf("el proceso PTY (PID %d) no terminó tras detenerlo", pid)
	}
}

func (p *unixPTY) Close() error {
	p.closeOnce.Do(func() {
		stopErr := p.Stop(300 * time.Millisecond)
		p.closed.Store(true)
		closeErr := p.ptmx.Close()
		if closeErr != nil && errors.Is(closeErr, fs.ErrClosed) {
			closeErr = nil
		}
		p.closeErr = errors.Join(stopErr, closeErr)
	})
	return p.closeErr
}
