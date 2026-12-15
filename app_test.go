package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileOperations(t *testing.T) {
	app := NewApp()
	root := t.TempDir()

	file, err := app.CreateFile(root, "main.go")
	if err != nil {
		t.Fatal(err)
	}
	if err := app.WriteFile(file, "package main\n"); err != nil {
		t.Fatal(err)
	}
	content, err := app.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if content != "package main\n" {
		t.Fatalf("unexpected content: %q", content)
	}

	dir, err := app.CreateDirectory(root, "src")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dir) != "src" {
		t.Fatalf("unexpected directory: %q", dir)
	}

	entries, err := app.ListDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
}

func TestDetectProject(t *testing.T) {
	app := NewApp()

	goRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(goRoot, "go.mod"), []byte("module example.test/project\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := app.DetectProject(goRoot); got != "go run ." {
		t.Fatalf("expected go run ., got %q", got)
	}

	pythonRoot := t.TempDir()
	if err := os.WriteFile(filepath.Join(pythonRoot, "main.py"), []byte("print('hello')\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := app.DetectProject(pythonRoot); got != "python3 main.py" {
		t.Fatalf("expected python3 main.py, got %q", got)
	}

	for _, test := range []struct {
		marker string
		file   string
		want   string
	}{
		{marker: "package.json", file: "package.json", want: "npm run dev"},
		{marker: "node.js", file: "main.js", want: "node main.js"},
		{marker: "typescript", file: "main.ts", want: "npx tsx main.ts"},
		{marker: "rust", file: "Cargo.toml", want: "cargo run"},
		{marker: "java", file: "pom.xml", want: "mvn exec:java"},
		{marker: "java-single", file: "Main.java", want: "java Main.java"},
		{marker: "dart", file: "main.dart", want: "dart run main.dart"},
		{marker: "ruby", file: "main.rb", want: "ruby main.rb"},
		{marker: "php", file: "index.php", want: "php index.php"},
		{marker: "cmake", file: "CMakeLists.txt", want: "cmake -S . -B build && cmake --build build"},
		{marker: "flutter", file: "pubspec.yaml", want: "flutter run"},
		{marker: "gradle", file: "build.gradle.kts", want: "gradle run"},
	} {
		t.Run(test.marker, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, test.file), nil, 0o644); err != nil {
				t.Fatal(err)
			}
			if got := app.DetectProject(root); got != test.want {
				t.Fatalf("expected %q, got %q", test.want, got)
			}
		})
	}
}

func TestSearchProject(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"src/main.go":                "package main\n// Needle is here\n",
		"node_modules/dependency.js": "needle should be ignored\n",
		"README.md":                  "No match\n",
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "image.bin"), []byte("needle\x00binary"), 0o644); err != nil {
		t.Fatal(err)
	}
	matches, err := SearchProject(root, "needle")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].Path != filepath.Join("src", "main.go") || matches[0].Line != 2 {
		t.Fatalf("unexpected search results: %#v", matches)
	}
	if _, err := SearchProject(root, " "); err == nil {
		t.Fatal("expected empty query to fail")
	}
}

func TestSettingsPersistAndValidate(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	app := NewApp()

	settings, err := app.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.Theme != "dark" || settings.FontSize != 14 || !settings.Minimap {
		t.Fatalf("unexpected defaults: %#v", settings)
	}
	settings.Theme = "light"
	settings.FontSize = 18
	settings.WordWrap = true
	settings.AutoSave = true
	if err := app.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	reloaded, err := app.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Theme != "light" || reloaded.FontSize != 18 || !reloaded.WordWrap || !reloaded.AutoSave {
		t.Fatalf("settings did not persist: %#v", reloaded)
	}
	reloaded.FontSize = 99
	if err := app.SaveSettings(reloaded); err == nil {
		t.Fatal("expected invalid font size to be rejected")
	}
}

func TestGitStatusStageAndCommit(t *testing.T) {
	root := t.TempDir()
	runGitTestCommand(t, root, "init")
	runGitTestCommand(t, root, "config", "user.name", "AKARI Test")
	runGitTestCommand(t, root, "config", "user.email", "akari-test@example.invalid")
	file := filepath.Join(root, "main.go")
	if err := os.WriteFile(file, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	state, err := GitStatus(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Files) != 1 || state.Files[0].Path != "main.go" {
		t.Fatalf("unexpected status: %#v", state.Files)
	}
	if err := GitStage(root, []string{"main.go"}); err != nil {
		t.Fatal(err)
	}
	if err := GitCommit(root, "initial commit"); err != nil {
		t.Fatal(err)
	}
	state, err = GitStatus(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(state.Files) != 0 {
		t.Fatalf("expected clean repository: %#v", state.Files)
	}
	if err := GitStage(root, []string{"../outside"}); err == nil {
		t.Fatal("expected traversal path to be rejected")
	}
	diff, err := GitDiff(root, "", false)
	if err != nil || strings.TrimSpace(diff) != "" {
		t.Fatalf("expected empty diff, got %q, error %v", diff, err)
	}
}

func TestGitDiffForStagedFile(t *testing.T) {
	root := t.TempDir()
	runGitTestCommand(t, root, "init")
	runGitTestCommand(t, root, "config", "user.name", "AKARI Test")
	runGitTestCommand(t, root, "config", "user.email", "akari-test@example.invalid")
	path := filepath.Join(root, "file.txt")
	if err := os.WriteFile(path, []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := GitStage(root, []string{"file.txt"}); err != nil {
		t.Fatal(err)
	}
	if err := GitCommit(root, "initial"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := GitStage(root, []string{"file.txt"}); err != nil {
		t.Fatal(err)
	}
	diff, err := GitDiff(root, "file.txt", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diff, "+second") || !strings.Contains(diff, "-first") {
		t.Fatalf("unexpected staged diff: %q", diff)
	}
}

func runGitTestCommand(t *testing.T, root string, args ...string) {
	t.Helper()
	if _, err := gitCommand(root, args...); err != nil {
		t.Fatal(err)
	}
}

func TestExtensionInstallAndToggle(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("APPDATA", t.TempDir())
	source := t.TempDir()
	manifest := map[string]string{
		"id": "sample.extension", "name": "Sample Extension",
		"version": "1.0.0", "description": "A test extension",
	}

	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "extension.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "README.md"), []byte("metadata only"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	if err := app.InstallExtension(source); err != nil {
		t.Fatal(err)
	}
	extensions, err := app.ListExtensions()
	if err != nil {
		t.Fatal(err)
	}
	if len(extensions) != 1 || extensions[0].Enabled {
		t.Fatalf("expected installed extension disabled by default: %#v", extensions)
	}
	if err := app.SetExtensionEnabled("sample.extension", true); err != nil {
		t.Fatal(err)
	}
	extensions, err = app.ListExtensions()
	if err != nil || len(extensions) != 1 || !extensions[0].Enabled {
		t.Fatalf("expected enabled extension: %#v, error %v", extensions, err)
	}
	if err := app.RemoveExtension("sample.extension"); err != nil {
		t.Fatal(err)
	}
	extensions, err = app.ListExtensions()
	if err != nil || len(extensions) != 0 {
		t.Fatalf("expected no installed extensions, got %#v, error %v", extensions, err)
	}
}

func TestExtensionInstallRejectsSourceContainingDestination(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("APPDATA", configDir)
	manifest := map[string]string{
		"id": "recursive.extension", "name": "Recursive Extension", "version": "1.0.0",
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "extension.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := NewApp().InstallExtension(configDir); err == nil {
		t.Fatal("expected extension source containing destination to be rejected")
	}
}
