//go:build windows

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func stopCommand(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	taskkill := exec.Command("taskkill", "/T", "/F", "/PID", fmt.Sprint(cmd.Process.Pid))
	if err := taskkill.Run(); err != nil {
		return fmt.Errorf("stop process tree: %w", err)
	}
	return nil
}

func (a *App) StartTerminal(cwd string) error {
	a.StopTerminal()
	if cwd == "" {
		cwd = a.projectRoot
	}
	if cwd == "" {
		cwd, _ = os.UserHomeDir()
	}

	cmd := exec.Command("cmd.exe")
	cmd.Dir = cwd
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return err
	}
	cmd.Stdout = writer
	cmd.Stderr = writer
	if err := cmd.Start(); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		_ = stdin.Close()
		return err
	}
	_ = writer.Close()

	a.terminalMu.Lock()
	a.terminalCommand = cmd
	a.terminalIn = stdin
	a.terminalOut = reader
	a.terminalMu.Unlock()

	go func() {
		_, readErr := io.Copy(eventWriter{ctx: a.ctx}, reader)
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			runtime.EventsEmit(a.ctx, "terminal-output", fmt.Sprintf("\r\n[AKARI] %v\r\n", readErr))
		}
		waitErr := cmd.Wait()
		if waitErr != nil {
			runtime.EventsEmit(a.ctx, "terminal-output", fmt.Sprintf("\r\n[AKARI] %v\r\n", waitErr))
		}
		runtime.EventsEmit(a.ctx, "terminal-exited", true)
	}()
	return nil
}
