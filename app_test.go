package main

import (
	"os"
	"path/filepath"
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
}
