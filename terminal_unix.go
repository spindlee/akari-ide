//go:build !windows

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/creack/pty"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func stopCommand(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}

func (a *App) StartTerminal(cwd string) error {
	a.StopTerminal()
	if cwd == "" {
		cwd = a.projectRoot
	}
	if cwd == "" {
		cwd, _ = os.UserHomeDir()
	}

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}
	cmd := exec.Command(shell)
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return err
	}

	a.terminalMu.Lock()
	a.terminalCommand = cmd
	a.terminalIn = ptmx
	a.terminalOut = ptmx
	a.terminalMu.Unlock()

	go func() {
		buffer := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buffer)
			if n > 0 {
				runtime.EventsEmit(a.ctx, "terminal-output", string(buffer[:n]))
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					runtime.EventsEmit(a.ctx, "terminal-output", fmt.Sprintf("\r\n[AKARI] %v\r\n", err))
				}
				break
			}
		}
		_ = cmd.Wait()
		runtime.EventsEmit(a.ctx, "terminal-exited", true)
	}()
	return nil
}
