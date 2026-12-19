package main

import (
	"bytes"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Diagnostic is one compiler message that the Problems panel can display.
type Diagnostic struct {
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

// BuildResult is returned by BuildFile and emitted as the build-finished event.
type BuildResult struct {
	Language    string       `json:"language"`
	Command     string       `json:"command"`
	ExitCode    int          `json:"exitCode"`
	Output      string       `json:"output"`
	Diagnostics []Diagnostic `json:"diagnostics"`
	DurationMs  int64        `json:"durationMs"`
}

// buildWriter streams command output to the terminal and keeps a bounded copy
// for diagnostics parsing.
type buildWriter struct {
	app *App
	mu  sync.Mutex
	buf bytes.Buffer
}

const maxBuildOutput = 4 << 20

func (w *buildWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	if w.buf.Len() < maxBuildOutput {
		remaining := maxBuildOutput - w.buf.Len()
		if len(data) > remaining {
			w.buf.Write(data[:remaining])
		} else {
			w.buf.Write(data)
		}
	}
	w.mu.Unlock()
	w.app.emit("terminal-output", string(data))
	return len(data), nil
}

func (w *buildWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

// emit sends a Wails event when the app is running inside the desktop shell.
func (a *App) emit(name string, data ...interface{}) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, name, data...)
}

var (
	locationPattern  = regexp.MustCompile(`^(.+?):(\d+):(?:(\d+):)?\s*(?:(fatal error|error|warning|note|info):\s*)?(.*)$`)
	rustArrowPattern = regexp.MustCompile(`^\s*-->\s+(.+?):(\d+):(\d+)\s*$`)
	rustHeadPattern  = regexp.MustCompile(`^(error|warning)(?:\[[^\]]+\])?:\s*(.*)$`)
	pythonPattern    = regexp.MustCompile(`^File "(.+)", line (\d+)`)
)

// parseDiagnostics extracts compiler messages from gcc/clang, rustc, Go,
// javac, Python and gfortran style output.
func parseDiagnostics(output string, cwd string) []Diagnostic {
	result := make([]Diagnostic, 0)
	seen := map[string]bool{}
	var pending *Diagnostic
	var rustHead *string
	rustSeverity := "error"

	add := func(diagnostic Diagnostic) {
		if diagnostic.Path == "" || diagnostic.Line <= 0 {
			return
		}
		if !filepath.IsAbs(diagnostic.Path) {
			diagnostic.Path = filepath.Join(cwd, diagnostic.Path)
		}
		diagnostic.Path = filepath.Clean(diagnostic.Path)
		if diagnostic.Severity == "" {
			diagnostic.Severity = "error"
		}
		key := diagnostic.Path + ":" + strconv.Itoa(diagnostic.Line) + ":" + diagnostic.Severity + ":" + diagnostic.Message
		if seen[key] || len(result) >= 200 {
			return
		}
		seen[key] = true
		result = append(result, diagnostic)
	}

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}

		if match := rustArrowPattern.FindStringSubmatch(line); match != nil {
			lineNumber, _ := strconv.Atoi(match[2])
			column, _ := strconv.Atoi(match[3])
			if rustHead != nil {
				add(Diagnostic{Path: match[1], Line: lineNumber, Column: column, Severity: rustSeverity, Message: *rustHead})
				rustHead = nil
			} else {
				pending = &Diagnostic{Path: match[1], Line: lineNumber, Column: column}
			}
			continue
		}

		if match := pythonPattern.FindStringSubmatch(line); match != nil {
			lineNumber, _ := strconv.Atoi(match[2])
			pending = &Diagnostic{Path: match[1], Line: lineNumber}
			continue
		}

		if match := locationPattern.FindStringSubmatch(line); match != nil {
			path := strings.TrimSpace(match[1])
			if strings.Contains(path, "***") || strings.HasPrefix(path, " ") || strings.Contains(path, "://") {
				continue
			}
			severity := match[4]
			message := strings.TrimSpace(match[5])
			if severity == "" {
				// Go and some other compilers omit the severity word.
				severity = "error"
				if strings.HasPrefix(message, "warning") || strings.HasPrefix(message, "note") {
					parts := strings.SplitN(message, ":", 2)
					severity = strings.ToLower(parts[0])
					if len(parts) == 2 {
						message = strings.TrimSpace(parts[1])
					}
				}
			}
			lineNumber, _ := strconv.Atoi(match[2])
			column := 0
			if match[3] != "" {
				column, _ = strconv.Atoi(match[3])
			}
			add(Diagnostic{Path: path, Line: lineNumber, Column: column, Severity: severity, Message: message})
			continue
		}

		if match := rustHeadPattern.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
			if pending != nil {
				add(Diagnostic{Path: pending.Path, Line: pending.Line, Column: pending.Column, Severity: match[1], Message: strings.TrimSpace(match[2])})
				pending = nil
			} else {
				next := strings.TrimSpace(match[2])
				rustHead = &next
				rustSeverity = match[1]
			}
			continue
		}

		if pending != nil && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") && strings.Contains(line, ":") {
			message := strings.TrimSpace(line)
			if index := strings.LastIndex(message, ": "); index >= 0 {
				message = strings.TrimSpace(message[index+2:])
			}
			add(Diagnostic{Path: pending.Path, Line: pending.Line, Column: pending.Column, Severity: "error", Message: message})
			pending = nil
		}
	}
	return result
}

func now() time.Time {
	return time.Now()
}

func since(start time.Time) int64 {
	return time.Since(start).Milliseconds()
}
