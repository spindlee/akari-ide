package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type FileEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
}

type App struct {
	ctx             context.Context
	terminalMu      sync.Mutex
	terminalCommand *exec.Cmd
	terminalIn      io.WriteCloser
	terminalOut     io.ReadCloser
	runMu           sync.Mutex
	runCommand      *exec.Cmd
	projectRoot     string
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(ctx context.Context) {
	a.StopTerminal()
	a.StopRun()
}

func (a *App) OpenProject() (string, error) {
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Open AKARI Project",
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	a.projectRoot = path
	return path, nil
}

func (a *App) ListDir(path string) ([]FileEntry, error) {
	if path == "" {
		path = a.projectRoot
	}
	if path == "" {
		return nil, errors.New("no project folder is open")
	}
	items, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].IsDir() != items[j].IsDir() {
			return items[i].IsDir()
		}
		return strings.ToLower(items[i].Name()) < strings.ToLower(items[j].Name())
	})
	result := make([]FileEntry, 0, len(items))
	for _, item := range items {
		info, err := item.Info()
		if err != nil {
			continue
		}
		result = append(result, FileEntry{
			Name:  item.Name(),
			Path:  filepath.Join(path, item.Name()),
			IsDir: item.IsDir(),
			Size:  info.Size(),
		})
	}
	return result, nil
}

func (a *App) ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) > 5*1024*1024 {
		return "", errors.New("file is larger than 5 MB")
	}
	return string(data), nil
}

func (a *App) WriteFile(path string, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}

func (a *App) CreateFile(parent string, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("file name is required")
	}
	path := filepath.Join(parent, filepath.Base(name))
	if _, err := os.Lstat(path); err == nil {
		return "", errors.New("a file or directory already exists at that path")
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) CreateDirectory(parent string, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("directory name is required")
	}
	path := filepath.Join(parent, filepath.Base(name))
	if err := os.Mkdir(path, 0o755); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) TerminalWrite(data string) error {
	a.terminalMu.Lock()
	input := a.terminalIn
	a.terminalMu.Unlock()
	if input == nil {
		return errors.New("terminal is not running")
	}
	_, err := input.Write([]byte(data))
	return err
}

func (a *App) StopTerminal() error {
	a.terminalMu.Lock()
	cmd := a.terminalCommand
	input := a.terminalIn
	output := a.terminalOut
	a.terminalCommand = nil
	a.terminalIn = nil
	a.terminalOut = nil
	a.terminalMu.Unlock()
	if input != nil {
		_ = input.Close()
	}
	if output != nil {
		_ = output.Close()
	}
	if cmd != nil && cmd.Process != nil {
		return stopCommand(cmd)
	}
	return nil
}

func (a *App) RunCommand(command string, cwd string) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return errors.New("command is required")
	}
	a.StopRun()
	a.StopTerminal()

	if cwd == "" {
		cwd = a.projectRoot
	}
	if cwd == "" {
		cwd, _ = os.UserHomeDir()
	}

	shell := "/bin/bash"
	if goruntime.GOOS == "windows" {
		shell = "cmd"
	}
	var cmd *exec.Cmd
	if goruntime.GOOS == "windows" {
		cmd = exec.Command(shell, "/C", command)
	} else {
		cmd = exec.Command(shell, "-lc", command)
	}
	cmd.Dir = cwd
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	a.runMu.Lock()
	a.runCommand = cmd
	a.runMu.Unlock()

	go func() {
		runtime.EventsEmit(a.ctx, "terminal-output", fmt.Sprintf("\r\n$ %s\r\n", command))
		var output sync.WaitGroup
		output.Add(2)
		go func() {
			defer output.Done()
			_, _ = io.Copy(eventWriter{ctx: a.ctx}, stdout)
		}()
		go func() {
			defer output.Done()
			_, _ = io.Copy(eventWriter{ctx: a.ctx}, stderr)
		}()
		output.Wait()
		waitErr := cmd.Wait()
		code := 0
		if waitErr != nil {
			code = 1
		}
		runtime.EventsEmit(a.ctx, "run-exited", code)
	}()
	return nil
}

type eventWriter struct {
	ctx context.Context
}

func (w eventWriter) Write(data []byte) (int, error) {
	runtime.EventsEmit(w.ctx, "terminal-output", string(data))
	return len(data), nil
}

func (a *App) StopRun() error {
	a.runMu.Lock()
	cmd := a.runCommand
	a.runCommand = nil
	a.runMu.Unlock()
	if cmd != nil && cmd.Process != nil {
		return stopCommand(cmd)
	}
	return nil
}

func (a *App) DetectProject(cwd string) string {
	if cwd == "" {
		cwd = a.projectRoot
	}
	if _, err := os.Stat(filepath.Join(cwd, "go.mod")); err == nil {
		return "go run ."
	}
	if _, err := os.Stat(filepath.Join(cwd, "package.json")); err == nil {
		return "npm run dev"
	}
	for _, name := range []string{"main.py", "app.py", "manage.py"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "python3 " + name
		}
	}
	for _, name := range []string{"main.js", "index.js"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "node " + name
		}
	}
	for _, name := range []string{"main.ts", "index.ts"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "npx tsx " + name
		}
	}
	for _, name := range []string{"Cargo.toml"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "cargo run"
		}
	}
	for _, name := range []string{"pubspec.yaml"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "flutter run"
		}
	}
	if _, gradleErr := os.Stat(filepath.Join(cwd, "build.gradle")); gradleErr == nil {
		return gradleRunCommand(cwd)
	}
	if _, gradleErr := os.Stat(filepath.Join(cwd, "build.gradle.kts")); gradleErr == nil {
		return gradleRunCommand(cwd)
	}
	for _, name := range []string{"pom.xml"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "mvn exec:java"
		}
	}
	if projects, _ := filepath.Glob(filepath.Join(cwd, "*.csproj")); len(projects) > 0 {
		return "dotnet run"
	}
	for _, name := range []string{"Main.java", "main.java"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "java " + name
		}
	}
	for _, name := range []string{"main.dart", "bin/main.dart"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "dart run " + filepath.ToSlash(name)
		}
		for _, name := range []string{"main.swift"} {
			if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
				return "swift " + name
			}
		}
	}
	for _, name := range []string{"main.rb", "app.rb"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "ruby " + name
		}
	}
	for _, name := range []string{"main.php", "index.php"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "php " + name
		}
	}
	for _, name := range []string{"CMakeLists.txt"} {
		if _, err := os.Stat(filepath.Join(cwd, name)); err == nil {
			return "cmake -S . -B build && cmake --build build"
		}
	}
	if _, err := os.Stat(filepath.Join(cwd, "Makefile")); err == nil {
		return "make"
	}
	if _, err := os.Stat(filepath.Join(cwd, "build.zig")); err == nil {
		return "zig build run"
	}
	if _, err := os.Stat(filepath.Join(cwd, "meson.build")); err == nil {
		return "meson compile -C build"
	}
	if _, err := os.Stat(filepath.Join(cwd, "dune-project")); err == nil {
		return "dune exec ./bin/main.exe"
	}
	if _, err := os.Stat(filepath.Join(cwd, "mix.exs")); err == nil {
		return "mix run"
	}
	if _, err := os.Stat(filepath.Join(cwd, "shard.yml")); err == nil {
		return "shards run"
	}
	if _, err := os.Stat(filepath.Join(cwd, "dub.json")); err == nil {
		return "dub run"
	}
	if _, err := os.Stat(filepath.Join(cwd, "project.clj")); err == nil {
		return "lein run"
	}
	if _, err := os.Stat(filepath.Join(cwd, "Package.swift")); err == nil {
		return "swift run"
	}
	if _, err := os.Stat(filepath.Join(cwd, "stack.yaml")); err == nil {
		return "stack run"
	}
	if _, err := os.Stat(filepath.Join(cwd, "deno.json")); err == nil {
		return "deno task start"
	}
	if _, err := os.Stat(filepath.Join(cwd, "composer.json")); err == nil {
		return "composer install && php -S localhost:8000"
	}
	return ""
}

func gradleRunCommand(cwd string) string {
	if goruntime.GOOS == "windows" {
		if _, err := os.Stat(filepath.Join(cwd, "gradlew.bat")); err == nil {
			return "gradlew.bat run"
		}
	} else if _, err := os.Stat(filepath.Join(cwd, "gradlew")); err == nil {
		return "./gradlew run"
	}
	return "gradle run"
}

func (a *App) SearchFiles(query string) ([]SearchMatch, error) {
	root := a.projectRoot
	if root == "" {
		return nil, errors.New("open a project folder before searching")
	}
	return SearchProject(root, query)
}

func (a *App) GetGitStatus() (GitState, error) {
	return GitStatus(a.projectRoot)
}

func (a *App) GetGitDiff(path string, staged bool) (string, error) {
	return GitDiff(a.projectRoot, path, staged)
}

func (a *App) StageGitFiles(paths []string) error {
	return GitStage(a.projectRoot, paths)
}

func (a *App) CommitGitChanges(message string) error {
	return GitCommit(a.projectRoot, message)
}

func (a *App) ChooseExtensionFolder() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select an AKARI extension folder",
	})
}

func (a *App) GetPlatform() map[string]string {
	return map[string]string{
		"os":      goruntime.GOOS,
		"arch":    goruntime.GOARCH,
		"started": time.Now().Format(time.RFC3339),
		"home":    os.Getenv("HOME"),
	}
}
