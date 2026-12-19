package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLanguageForFile(t *testing.T) {
	cases := map[string]string{
		"main.c":         "c",
		"lib.h":          "c",
		"main.cpp":       "cpp",
		"main.rs":        "rust",
		"hello.bf":       "brainfuck",
		"image.b":        "brainfuck",
		"calc.fth":       "forth",
		"calc.forth":     "forth",
		"main.zig":       "zig",
		"main.zig.zon":   "zig",
		"app.py":         "python",
		"index.tsx":      "typescript",
		"Main.java":      "java",
		"CMakeLists.txt": "cmake",
		"Makefile":       "make",
		"script.awk":     "awk",
		"notes.md":       "markdown",
	}
	for name, want := range cases {
		language, ok := LanguageForFile(name)
		if !ok || language.ID != want {
			t.Fatalf("LanguageForFile(%q) = %q, %v; want %q", name, language.ID, ok, want)
		}
	}
	if _, ok := LanguageForFile("unknown.zzz"); ok {
		t.Fatal("expected unknown extension to have no language")
	}
}

func TestLanguageCommandRendering(t *testing.T) {
	language, _ := LanguageByID("python")
	command, err := languageCommand(language, "run", "/tmp/demo/app.py", "/tmp/out", "/tmp/demo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(command, "app.py") || strings.Contains(command, "{") {
		t.Fatalf("unexpected command: %q", command)
	}

	editorOnly, _ := LanguageByID("markdown")
	if _, err := languageCommand(editorOnly, "run", "/tmp/readme.md", "/tmp/out", "/tmp"); err == nil {
		t.Fatal("expected editor-only language to report no compiler")
	}

	cLanguage, _ := LanguageByID("c")
	command, err = languageCommand(cLanguage, "build", "/tmp/demo/main.c", "/tmp/out", "/tmp/demo")
	if err == nil && (strings.Contains(command, "{") || !strings.Contains(command, "main.c")) {
		t.Fatalf("unexpected rendered C command: %q", command)
	}
}

func TestBrainfuckInterpreter(t *testing.T) {
	var out strings.Builder
	// Adds 8*8+1 = 65 ('A') to the second cell and prints it.
	if err := runBrainfuck("++++++++[>++++++++<-]>+.", strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "A" {
		t.Fatalf("expected A, got %q", out.String())
	}

	c := brainfuckToC("+.")
	if !strings.Contains(c, "putchar(tape[ptr])") || !strings.Contains(c, "calloc(30000") {
		t.Fatalf("unexpected generated C: %s", c)
	}
}

func TestForthInterpreter(t *testing.T) {
	cases := []struct {
		source string
		want   string
	}{
		{"2 3 + . cr", "5 \n"},
		{`." Hello, Forth!" cr`, "Hello, Forth!\n"},
		{": square dup * ; 7 square . cr", "49 \n"},
		{": countdown 5 begin dup . 1- dup 0= until drop ; countdown cr", "5 4 3 2 1 \n"},
		{": stars 0 do 42 emit loop ; 3 stars cr", "***\n"},
		{"10 constant ten ten 5 + . cr", "15 \n"},
		{"variable counter 41 counter ! 1 counter +! counter @ . cr", "42 \n"},
		{"hex ff . decimal 10 . cr", "FF 10 \n"},
		{": fact dup 1 > if dup 1- recurse * else drop 1 then ; 5 fact . cr", "120 \n"},
		{": choose true if 1 emit else 2 emit then ; choose cr", "\x01\n"},
		{": maybe false if 1 emit else 2 emit then ; maybe cr", "\x02\n"},
	}
	for _, test := range cases {
		var out strings.Builder
		if err := runForth(test.source, strings.NewReader(""), &out); err != nil {
			t.Fatalf("runForth(%q) failed: %v", test.source, err)
		}
		if out.String() != test.want {
			t.Fatalf("runForth(%q) = %q, want %q", test.source, out.String(), test.want)
		}
	}

	var out strings.Builder
	if err := runForth(": broken unknown-word ;", strings.NewReader(""), &out); err == nil {
		t.Fatal("expected unknown word error")
	}
}

func TestParseDiagnostics(t *testing.T) {
	output := strings.Join([]string{
		"main.c:3:5: error: 'x' undeclared",
		"main.c:4:1: warning: unused variable 'y'",
		"./main.go:7:2: undefined: missing",
		"error[E0308]: mismatched types",
		" --> src/main.rs:9:13",
		`  File "/tmp/app.py", line 12`,
		"ValueError: bad value",
	}, "\n")
	result := parseDiagnostics(output, "/tmp/project")
	if len(result) < 4 {
		t.Fatalf("expected diagnostics, got %#v", result)
	}
	if result[0].Line != 3 || result[0].Column != 5 || result[0].Severity != "error" {
		t.Fatalf("unexpected first diagnostic: %#v", result[0])
	}
	if !strings.HasSuffix(result[0].Path, filepath.Join("tmp", "project", "main.c")) {
		t.Fatalf("expected absolute path, got %q", result[0].Path)
	}
	foundRust := false
	for _, diagnostic := range result {
		if strings.HasSuffix(diagnostic.Path, "main.rs") && diagnostic.Line == 9 {
			foundRust = true
		}
	}
	if !foundRust {
		t.Fatalf("expected rust diagnostic, got %#v", result)
	}
}

func TestBuildFileBrainfuckAndForth(t *testing.T) {
	app := NewApp()
	root := t.TempDir()

	bf := filepath.Join(root, "hello.bf")
	if err := os.WriteFile(bf, []byte("++++++++[>++++++++<-]>+."), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := app.BuildFile(bf, "", "run")
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 0 || !strings.Contains(result.Output, "A") {
		t.Fatalf("unexpected brainfuck result: %#v", result)
	}
	if result.Language != "brainfuck" {
		t.Fatalf("unexpected language: %q", result.Language)
	}

	forth := filepath.Join(root, "hello.fth")
	if err := os.WriteFile(forth, []byte("2 3 + . cr"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err = app.BuildFile(forth, "", "run")
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 0 || !strings.Contains(result.Output, "5 ") {
		t.Fatalf("unexpected forth result: %#v", result)
	}

	if _, err := app.BuildFile(forth, "forth", "build"); err == nil {
		t.Fatal("expected Forth build to be rejected")
	}
}

func TestBuildFileCIfCompilerAvailable(t *testing.T) {
	if _, err := exec.LookPath("cc"); err != nil {
		if _, gccErr := exec.LookPath("gcc"); gccErr != nil {
			t.Skip("no C compiler installed")
		}
	}
	app := NewApp()
	root := t.TempDir()
	source := filepath.Join(root, "answer.c")
	if err := os.WriteFile(source, []byte("#include <stdio.h>\nint main(void){ printf(\"forty-%d\\n\", 42); return 0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := app.BuildFile(source, "c", "run")
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 0 || !strings.Contains(result.Output, "forty-42") {
		t.Fatalf("unexpected C result: %#v", result)
	}

	broken := filepath.Join(root, "broken.c")
	if err := os.WriteFile(broken, []byte("int main(void){ return missing_symbol; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err = app.BuildFile(broken, "c", "run")
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode == 0 || len(result.Diagnostics) == 0 {
		t.Fatalf("expected compile failure with diagnostics: %#v", result)
	}
}

func TestAllLanguagesHaveUniqueIDsAndExtensions(t *testing.T) {
	ids := map[string]bool{}
	extensions := map[string]string{}
	for _, language := range AllLanguages() {
		if language.ID == "" || language.Name == "" || language.Monaco == "" {
			t.Fatalf("incomplete language entry: %#v", language)
		}
		if ids[language.ID] {
			t.Fatalf("duplicate language id %q", language.ID)
		}
		ids[language.ID] = true
		for _, ext := range language.Extensions {
			if previous, exists := extensions[strings.ToLower(ext)]; exists {
				t.Fatalf("extension %q claimed by both %q and %q", ext, previous, language.ID)
			}
			extensions[strings.ToLower(ext)] = language.ID
		}
	}
}
