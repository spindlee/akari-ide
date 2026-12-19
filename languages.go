package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
)

// Language describes how AKARI IDE highlights, compiles and runs one language.
//
// Build and Run are shell command templates. The following placeholders are
// replaced before execution:
//
//	{file}  absolute path of the source file
//	{stem}  source file name without its extension
//	{dir}   directory that contains the source file
//	{root}  project root (empty when no folder is open)
//	{out}   output path inside a fresh temporary build directory
//	{tool}  first available binary from Toolchains[0]
//	{tool2} first available binary from Toolchains[1]
//
// Toolchains entries list alternatives separated by "|". A language with no
// toolchains uses a built-in engine (Engine) or is editor-only.
type Language struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Extensions []string `json:"extensions"`
	Filenames  []string `json:"filenames"`
	Monaco     string   `json:"monaco"`
	Toolchains []string `json:"toolchains"`
	Build      string   `json:"build"`
	Run        string   `json:"run"`
	Note       string   `json:"note"`
	Engine     string   `json:"engine"`
}

// languageRegistry is the single source of truth for language support. It is
// intentionally a plain slice: adding a language is one entry, and the editor,
// compiler detection and status bar all pick it up.
var languageRegistry = []Language{
	// Compiled languages
	{ID: "c", Name: "C", Extensions: []string{"c", "h"}, Monaco: "c", Toolchains: []string{"cc|gcc|clang"},
		Build: "{tool} -std=c17 -O2 -Wall -Wextra -o {out} {file} -lm", Run: "{out}"},
	{ID: "cpp", Name: "C++", Extensions: []string{"cpp", "cc", "cxx", "c++", "hpp", "hxx", "hh", "h++"}, Monaco: "cpp",
		Toolchains: []string{"c++|g++|clang++"},
		Build:      "{tool} -std=c++20 -O2 -Wall -Wextra -o {out} {file} -lm", Run: "{out}"},
	{ID: "objective-c", Name: "Objective-C", Extensions: []string{"m", "mm"}, Monaco: "objective-c", Toolchains: []string{"cc|clang"},
		Build: "{tool} -o {out} {file}", Run: "{out}"},
	{ID: "rust", Name: "Rust", Extensions: []string{"rs"}, Monaco: "rust", Toolchains: []string{"rustc"},
		Build: "rustc -O -o {out} {file}", Run: "{out}"},
	{ID: "go", Name: "Go", Extensions: []string{"go"}, Monaco: "go", Toolchains: []string{"go"},
		Build: "go build -o {out} {file}", Run: "{out}"},
	{ID: "zig", Name: "Zig", Extensions: []string{"zig", "zon"}, Monaco: "zig", Toolchains: []string{"zig"},
		Build: "zig build-exe {file} -O ReleaseSafe -femit-bin={out}", Run: "{out}"},
	{ID: "nim", Name: "Nim", Extensions: []string{"nim", "nims"}, Monaco: "nim", Toolchains: []string{"nim"},
		Build: "nim c -d:release --out:{out} {file}", Run: "{out}"},
	{ID: "d", Name: "D", Extensions: []string{"d", "di"}, Monaco: "d", Toolchains: []string{"dmd|ldc2"},
		Build: "{tool} -O -of={out} {file}", Run: "{out}"},
	{ID: "crystal", Name: "Crystal", Extensions: []string{"cr"}, Monaco: "crystal", Toolchains: []string{"crystal"},
		Build: "crystal build --release -o {out} {file}", Run: "{out}"},
	{ID: "v", Name: "V", Extensions: []string{"v", "vsh"}, Monaco: "v", Toolchains: []string{"v"},
		Build: "v -o {out} {file}", Run: "{out}"},
	{ID: "odin", Name: "Odin", Extensions: []string{"odin"}, Monaco: "odin", Toolchains: []string{"odin"},
		Build: "odin build {file} -out:{out}", Run: "{out}"},
	{ID: "hare", Name: "Hare", Extensions: []string{"ha"}, Monaco: "hare", Toolchains: []string{"hare"},
		Build: "hare build -o {out} {file}", Run: "{out}"},
	{ID: "ada", Name: "Ada", Extensions: []string{"adb", "ads"}, Monaco: "ada", Toolchains: []string{"gnatmake"},
		Build: "gnatmake -o {out} {file}", Run: "{out}"},
	{ID: "pascal", Name: "Pascal", Extensions: []string{"pas", "pp", "dpr"}, Monaco: "pascal", Toolchains: []string{"fpc"},
		Build: "fpc -O2 -o{out} {file}", Run: "{out}"},
	{ID: "fortran", Name: "Fortran", Extensions: []string{"f", "f77", "f90", "f95", "f03", "f08", "for"}, Monaco: "fortran",
		Toolchains: []string{"gfortran"}, Build: "gfortran -O2 -o {out} {file}", Run: "{out}"},
	{ID: "cobol", Name: "COBOL", Extensions: []string{"cob", "cbl", "cpy"}, Monaco: "cobol", Toolchains: []string{"cobc"},
		Build: "cobc -x -O2 -o {out} {file}", Run: "{out}"},
	{ID: "asm", Name: "Assembly (GAS)", Extensions: []string{"asm", "s"}, Monaco: "asm", Toolchains: []string{"cc|gcc|clang"},
		Build: "{tool} -o {out} {file}", Run: "{out}"},
	{ID: "nasm", Name: "NASM", Extensions: []string{"nasm"}, Monaco: "nasm", Toolchains: []string{"nasm"},
		Build: "nasm -f elf64 {file} -o {out}.o", Run: "ld -o {out} {out}.o && {out}"},
	{ID: "java", Name: "Java", Extensions: []string{"java"}, Monaco: "java", Toolchains: []string{"javac"},
		Build: "javac -d {out}.classes {file}", Run: "java -cp {out}.classes {stem}"},
	{ID: "kotlin", Name: "Kotlin", Extensions: []string{"kt", "kts"}, Monaco: "kotlin", Toolchains: []string{"kotlinc"},
		Build: "kotlinc {file} -include-runtime -d {out}.jar", Run: "java -jar {out}.jar"},
	{ID: "scala", Name: "Scala", Extensions: []string{"scala", "sc"}, Monaco: "scala", Toolchains: []string{"scala-cli"},
		Run: "scala-cli run {file}"},
	{ID: "groovy", Name: "Groovy", Extensions: []string{"groovy", "gvy", "gy", "gsh"}, Monaco: "groovy", Toolchains: []string{"groovy"},
		Run: "groovy {file}"},
	{ID: "clojure", Name: "Clojure", Extensions: []string{"clj", "cljs", "cljc", "edn"}, Monaco: "clojure", Toolchains: []string{"clojure"},
		Run: "clojure {file}"},
	{ID: "csharp", Name: "C#", Extensions: []string{"cs"}, Monaco: "csharp", Toolchains: []string{"mcs|csc"},
		Build: "{tool} -out:{out}.exe {file}", Run: "mono {out}.exe"},
	{ID: "fsharp", Name: "F#", Extensions: []string{"fs", "fsi", "fsx"}, Monaco: "fsharp", Toolchains: []string{"dotnet"},
		Run: "dotnet fsi {file}"},
	{ID: "vbnet", Name: "Visual Basic .NET", Extensions: []string{"vb"}, Monaco: "vb", Toolchains: []string{"vbnc"},
		Build: "vbnc -out:{out}.exe {file}", Run: "mono {out}.exe"},
	{ID: "swift", Name: "Swift", Extensions: []string{"swift"}, Monaco: "swift", Toolchains: []string{"swiftc"},
		Build: "swiftc -O -o {out} {file}", Run: "{out}"},
	{ID: "dart", Name: "Dart", Extensions: []string{"dart"}, Monaco: "dart", Toolchains: []string{"dart"},
		Run: "dart run {file}"},
	{ID: "julia", Name: "Julia", Extensions: []string{"jl"}, Monaco: "julia", Toolchains: []string{"julia"},
		Run: "julia {file}"},
	{ID: "haskell", Name: "Haskell", Extensions: []string{"hs", "lhs"}, Monaco: "haskell", Toolchains: []string{"runghc"},
		Run: "runghc {file}"},
	{ID: "ocaml", Name: "OCaml", Extensions: []string{"ml", "mli"}, Monaco: "ocaml", Toolchains: []string{"ocaml"},
		Run: "ocaml {file}"},
	{ID: "sml", Name: "Standard ML", Extensions: []string{"sml", "fun", "sig"}, Monaco: "sml", Toolchains: []string{"sml"},
		Run: "sml {file}"},
	{ID: "erlang", Name: "Erlang", Extensions: []string{"erl", "hrl"}, Monaco: "erlang", Toolchains: []string{"escript"},
		Run: "escript {file}"},
	{ID: "elixir", Name: "Elixir", Extensions: []string{"ex", "exs"}, Monaco: "elixir", Toolchains: []string{"elixir"},
		Run: "elixir {file}"},
	{ID: "lisp", Name: "Common Lisp", Extensions: []string{"lisp", "lsp", "cl", "el"}, Monaco: "commonlisp",
		Toolchains: []string{"sbcl|clisp"}, Run: "{tool} --script {file}"},
	{ID: "scheme", Name: "Scheme", Extensions: []string{"scm", "ss", "sls", "sld"}, Monaco: "scheme",
		Toolchains: []string{"guile"}, Run: "guile -s {file}"},
	{ID: "racket", Name: "Racket", Extensions: []string{"rkt", "rktl"}, Monaco: "racket", Toolchains: []string{"racket"},
		Run: "racket {file}"},
	{ID: "prolog", Name: "Prolog", Extensions: []string{"pro", "prolog"}, Monaco: "prolog", Toolchains: []string{"swipl"},
		Run: "swipl -q -t halt {file}"},

	// Languages with a built-in engine (no external compiler required)
	{ID: "forth", Name: "Forth", Extensions: []string{"fth", "forth", "4th"}, Monaco: "forth",
		Toolchains: []string{"gforth"}, Run: "gforth {file} -e bye", Engine: "forth",
		Note: "Uses gforth when installed, otherwise AKARI's built-in Forth interpreter."},
	{ID: "brainfuck", Name: "Brainfuck", Extensions: []string{"bf", "b"}, Monaco: "brainfuck",
		Toolchains: []string{"cc|gcc|clang"}, Engine: "brainfuck",
		Note: "AKARI compiles Brainfuck to C with the system C compiler, with a built-in interpreter fallback."},
	{ID: "befunge", Name: "Befunge-93", Extensions: []string{"b93", "bf93"}, Monaco: "befunge",
		Toolchains: []string{"cfunge"}, Run: "cfunge {file}"},

	// Interpreted languages
	{ID: "python", Name: "Python", Extensions: []string{"py", "pyw", "pyi"}, Monaco: "python",
		Toolchains: []string{"python3|python"}, Run: "{tool} {file}"},
	{ID: "ruby", Name: "Ruby", Extensions: []string{"rb", "rake", "gemspec", "ru"}, Monaco: "ruby",
		Toolchains: []string{"ruby"}, Run: "ruby {file}"},
	{ID: "perl", Name: "Perl", Extensions: []string{"pl", "pm", "t"}, Monaco: "perl",
		Toolchains: []string{"perl"}, Run: "perl {file}"},
	{ID: "php", Name: "PHP", Extensions: []string{"php", "phtml", "php5"}, Monaco: "php",
		Toolchains: []string{"php"}, Run: "php {file}"},
	{ID: "lua", Name: "Lua", Extensions: []string{"lua"}, Monaco: "lua", Toolchains: []string{"lua"},
		Run: "lua {file}"},
	{ID: "luau", Name: "Luau", Extensions: []string{"luau"}, Monaco: "lua", Toolchains: []string{"luau"},
		Run: "luau {file}"},
	{ID: "tcl", Name: "Tcl", Extensions: []string{"tcl"}, Monaco: "tcl", Toolchains: []string{"tclsh"},
		Run: "tclsh {file}"},
	{ID: "r", Name: "R", Extensions: []string{"r", "rmd"}, Monaco: "r", Toolchains: []string{"Rscript"},
		Run: "Rscript {file}"},
	{ID: "matlab", Name: "MATLAB / Octave", Extensions: []string{"mlx"}, Monaco: "matlab", Toolchains: []string{"octave"},
		Run: "octave --no-gui {file}"},
	{ID: "raku", Name: "Raku", Extensions: []string{"raku", "p6", "pm6"}, Monaco: "raku", Toolchains: []string{"raku"},
		Run: "raku {file}"},
	{ID: "sql", Name: "SQL", Extensions: []string{"sql"}, Monaco: "sql", Toolchains: []string{"sqlite3"},
		Run: "sqlite3 -bail {file}"},
	{ID: "shell", Name: "Shell", Extensions: []string{"sh", "bash", "zsh", "ksh"}, Monaco: "shell",
		Toolchains: []string{"bash"}, Run: "bash {file}"},
	{ID: "fish", Name: "Fish", Extensions: []string{"fish"}, Monaco: "shell", Toolchains: []string{"fish"},
		Run: "fish {file}"},
	{ID: "powershell", Name: "PowerShell", Extensions: []string{"ps1", "psm1", "psd1"}, Monaco: "powershell",
		Toolchains: []string{"pwsh"}, Run: "pwsh -NoProfile -File {file}"},
	{ID: "batch", Name: "Batch", Extensions: []string{"bat", "cmd"}, Monaco: "bat",
		Note: "Runs with cmd.exe on Windows.", Run: "cmd /c {file}"},
	{ID: "javascript", Name: "JavaScript", Extensions: []string{"js", "mjs", "cjs", "jsx"}, Monaco: "javascript",
		Toolchains: []string{"node"}, Run: "node {file}"},
	{ID: "typescript", Name: "TypeScript", Extensions: []string{"ts", "mts", "cts", "tsx"}, Monaco: "typescript",
		Toolchains: []string{"tsx|ts-node"}, Run: "{tool} {file}"},
	{ID: "coffee", Name: "CoffeeScript", Extensions: []string{"coffee", "litcoffee"}, Monaco: "coffeescript",
		Toolchains: []string{"coffee"}, Run: "coffee {file}"},
	{ID: "elm", Name: "Elm", Extensions: []string{"elm"}, Monaco: "elm", Toolchains: []string{"elm"},
		Build: "elm make {file} --output={out}.js"},
	{ID: "solidity", Name: "Solidity", Extensions: []string{"sol"}, Monaco: "solidity", Toolchains: []string{"solc"},
		Run: "solc {file}"},
	{ID: "vala", Name: "Vala", Extensions: []string{"vala", "vapi"}, Monaco: "vala", Toolchains: []string{"valac"},
		Build: "valac -o {out} {file}", Run: "{out}"},
	{ID: "haxe", Name: "Haxe", Extensions: []string{"hx"}, Monaco: "haxe", Toolchains: []string{"haxe"},
		Run: "haxe -main {stem} --interp"},
	{ID: "nix", Name: "Nix", Extensions: []string{"nix"}, Monaco: "nix", Toolchains: []string{"nix-instantiate"},
		Run: "nix-instantiate --eval {file}"},
	{ID: "mojo", Name: "Mojo", Extensions: []string{"mojo", "🔥"}, Monaco: "python", Toolchains: []string{"mojo"},
		Run: "mojo run {file}"},
	{ID: "ballerina", Name: "Ballerina", Extensions: []string{"bal"}, Monaco: "ballerina", Toolchains: []string{"bal"},
		Run: "bal run {file}"},

	// Hardware description and shader languages
	{ID: "verilog", Name: "Verilog", Extensions: []string{"vh", "vlog"}, Monaco: "verilog", Toolchains: []string{"iverilog"},
		Build: "iverilog -o {out} {file}", Run: "vvp {out}"},
	{ID: "systemverilog", Name: "SystemVerilog", Extensions: []string{"sv", "svh"}, Monaco: "systemverilog",
		Toolchains: []string{"iverilog"}, Build: "iverilog -g2012 -o {out} {file}", Run: "vvp {out}"},
	{ID: "vhdl", Name: "VHDL", Extensions: []string{"vhd", "vhdl"}, Monaco: "vhdl", Toolchains: []string{"ghdl"},
		Run: "ghdl -a {file} && ghdl -e {stem} && ghdl -r {stem}"},
	{ID: "glsl", Name: "GLSL", Extensions: []string{"glsl", "vert", "frag", "geom", "comp"}, Monaco: "glsl",
		Toolchains: []string{"glslangValidator"}, Run: "glslangValidator {file}"},
	{ID: "cuda", Name: "CUDA", Extensions: []string{"cu", "cuh"}, Monaco: "cuda", Toolchains: []string{"nvcc"},
		Build: "nvcc -O2 -o {out} {file}", Run: "{out}"},
	{ID: "wat", Name: "WebAssembly Text", Extensions: []string{"wat"}, Monaco: "wat", Toolchains: []string{"wat2wasm"},
		Build: "wat2wasm {file} -o {out}.wasm"},

	// Build systems, scripting and document formats
	{ID: "cmake", Name: "CMake", Filenames: []string{"CMakeLists.txt"}, Monaco: "cmake", Toolchains: []string{"cmake"},
		Build: "cmake -S {dir} -B {dir}/build && cmake --build {dir}/build"},
	{ID: "make", Name: "Makefile", Filenames: []string{"Makefile", "makefile", "GNUmakefile"}, Monaco: "makefile",
		Toolchains: []string{"make"}, Run: "make -C {dir}"},
	{ID: "dockerfile", Name: "Dockerfile", Filenames: []string{"Dockerfile", "Containerfile"}, Monaco: "dockerfile",
		Note: "Editor support only; building images is done with docker build."},
	{ID: "terraform", Name: "Terraform", Extensions: []string{"tf", "tfvars"}, Monaco: "hcl",
		Toolchains: []string{"terraform"}, Run: "terraform -chdir={dir} validate"},
	{ID: "hcl", Name: "HCL", Extensions: []string{"hcl"}, Monaco: "hcl"},
	{ID: "protobuf", Name: "Protocol Buffers", Extensions: []string{"proto"}, Monaco: "protobuf",
		Toolchains: []string{"protoc"}, Build: "protoc --descriptor_set_out={out}.pb {file}"},
	{ID: "graphql", Name: "GraphQL", Extensions: []string{"graphql", "gql"}, Monaco: "graphql"},
	{ID: "json", Name: "JSON", Extensions: []string{"json", "jsonc", "geojson"}, Monaco: "json"},
	{ID: "yaml", Name: "YAML", Extensions: []string{"yaml", "yml"}, Monaco: "yaml"},
	{ID: "toml", Name: "TOML", Extensions: []string{"toml"}, Monaco: "ini"},
	{ID: "ini", Name: "INI", Extensions: []string{"ini", "conf", "cfg", "properties"}, Monaco: "ini"},
	{ID: "xml", Name: "XML", Extensions: []string{"xml", "xsd", "xsl", "svg"}, Monaco: "xml"},
	{ID: "html", Name: "HTML", Extensions: []string{"html", "htm", "xhtml", "vue", "svelte"}, Monaco: "html"},
	{ID: "css", Name: "CSS", Extensions: []string{"css"}, Monaco: "css"},
	{ID: "scss", Name: "SCSS", Extensions: []string{"scss"}, Monaco: "scss", Toolchains: []string{"sass"},
		Build: "sass {file} {out}.css"},
	{ID: "less", Name: "Less", Extensions: []string{"less"}, Monaco: "less", Toolchains: []string{"lessc"},
		Build: "lessc {file} {out}.css"},
	{ID: "markdown", Name: "Markdown", Extensions: []string{"md", "mdx", "markdown"}, Monaco: "markdown"},
	{ID: "latex", Name: "LaTeX", Extensions: []string{"tex", "sty", "cls"}, Monaco: "latex", Toolchains: []string{"pdflatex"},
		Build: "pdflatex -interaction=nonstopmode -output-directory={dir} {file}"},
	{ID: "typst", Name: "Typst", Extensions: []string{"typ"}, Monaco: "typst", Toolchains: []string{"typst"},
		Build: "typst compile {file} {out}.pdf"},
	{ID: "awk", Name: "AWK", Extensions: []string{"awk"}, Monaco: "awk", Toolchains: []string{"awk"},
		Run: "awk -f {file}"},
	{ID: "sed", Name: "Sed", Extensions: []string{"sed"}, Monaco: "sed", Toolchains: []string{"sed"},
		Run: "sed -f {file}"},
	{ID: "smalltalk", Name: "Smalltalk", Extensions: []string{"st"}, Monaco: "st", Toolchains: []string{"gst"},
		Run: "gst {file}"},
	{ID: "rexx", Name: "REXX", Extensions: []string{"rexx", "rex"}, Monaco: "rexx", Toolchains: []string{"rexx"},
		Run: "rexx {file}"},
}

var (
	languageByID   = map[string]Language{}
	languageByExt  = map[string]Language{}
	languageByFile = map[string]Language{}
)

func init() {
	for _, language := range languageRegistry {
		languageByID[language.ID] = language
		for _, ext := range language.Extensions {
			if _, exists := languageByExt[strings.ToLower(ext)]; !exists {
				languageByExt[strings.ToLower(ext)] = language
			}
		}
		for _, name := range language.Filenames {
			languageByFile[strings.ToLower(name)] = language
		}
	}
}

// AllLanguages returns the registry in a stable, display-friendly order.
func AllLanguages() []Language {
	result := make([]Language, len(languageRegistry))
	copy(result, languageRegistry)
	sort.SliceStable(result, func(i, j int) bool {
		return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
	})
	return result
}

// LanguageByID looks a language up by its registry identifier.
func LanguageByID(id string) (Language, bool) {
	language, ok := languageByID[strings.ToLower(strings.TrimSpace(id))]
	return language, ok
}

// LanguageForFile picks a language from a file name, preferring exact file
// names such as Makefile over extensions.
func LanguageForFile(path string) (Language, bool) {
	base := filepath.Base(path)
	if language, ok := languageByFile[strings.ToLower(base)]; ok {
		return language, true
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(base)), ".")
	if language, ok := languageByExt[ext]; ok {
		return language, true
	}
	return Language{}, false
}

// ListLanguages exposes the registry to the frontend.
func (a *App) ListLanguages() []Language {
	return AllLanguages()
}

// GetToolchains reports, per language, the resolved compiler/interpreter path
// (empty when nothing is installed).
func (a *App) GetToolchains() map[string]string {
	result := make(map[string]string, len(languageRegistry))
	for _, language := range languageRegistry {
		path := ""
		if len(language.Toolchains) > 0 {
			if tool, ok := resolveTool(language.Toolchains[0]); ok {
				path = tool
			}
		}
		result[language.ID] = path
	}
	return result
}

// resolveTool picks the first installed binary from an alternatives list such
// as "cc|gcc|clang".
func resolveTool(spec string) (string, bool) {
	for _, candidate := range strings.Split(spec, "|") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if path, err := exec.LookPath(candidate); err == nil {
			return path, true
		}
	}
	return "", false
}

// languageCommand renders the shell command for a language in the requested
// mode ("build" or "run").
func languageCommand(language Language, mode, file, outDir, root string) (string, error) {
	if mode != "build" && mode != "run" {
		return "", fmt.Errorf("unknown build mode %q", mode)
	}
	if language.Build == "" && language.Run == "" {
		return "", fmt.Errorf("%s is an editor-only language: no compiler is configured", language.Name)
	}
	if mode == "build" && language.Build == "" {
		return "", fmt.Errorf("%s is interpreted: there is nothing to compile, use Run", language.Name)
	}

	replacements := map[string]string{
		"{file}": shellQuote(file),
		"{stem}": shellQuote(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))),
		"{dir}":  shellQuote(filepath.Dir(file)),
		"{root}": shellQuote(root),
		"{out}":  shellQuote(outDir),
	}
	tools := make([]string, 0, len(language.Toolchains))
	for _, spec := range language.Toolchains {
		tool, ok := resolveTool(spec)
		if !ok {
			return "", fmt.Errorf("toolchain not installed: %s (needed by %s)", strings.ReplaceAll(spec, "|", " or "), language.Name)
		}
		tools = append(tools, tool)
	}
	if len(tools) > 0 {
		replacements["{tool}"] = shellQuote(tools[0])
	}
	if len(tools) > 1 {
		replacements["{tool2}"] = shellQuote(tools[1])
	}

	expand := func(template string) string {
		for placeholder, value := range replacements {
			template = strings.ReplaceAll(template, placeholder, value)
		}
		return template
	}

	build := expand(language.Build)
	run := expand(language.Run)
	switch mode {
	case "build":
		return build, nil
	default:
		if build == "" {
			return run, nil
		}
		if run == "" {
			return build, nil
		}
		return build + " && " + run, nil
	}
}

// shellQuote wraps a value so it survives one pass through a POSIX shell (or
// cmd.exe on Windows). On Windows simple paths are left unquoted so cmd.exe
// does not misparse a command whose first token is quoted.
func shellQuote(value string) string {
	if goruntime.GOOS == "windows" {
		if value == "" {
			return `""`
		}
		if !strings.ContainsAny(value, " \t\n\r\"&|<>^()%!") {
			return value
		}
		return `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
	}
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

// outputPath returns the binary produced by a compiled language.
func outputPath(outDir, file string) string {
	name := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	path := filepath.Join(outDir, name)
	if goruntime.GOOS == "windows" {
		path += ".exe"
	}
	return path
}

// BuildFile compiles and/or runs a single source file with the language's real
// toolchain. Compiler output is streamed to the terminal and parsed into
// diagnostics for the Problems panel.
func (a *App) BuildFile(path string, languageID string, mode string) (BuildResult, error) {
	if strings.TrimSpace(path) == "" {
		return BuildResult{}, fmt.Errorf("open a file before building")
	}
	if mode == "" {
		mode = "run"
	}
	info, err := os.Stat(path)
	if err != nil {
		return BuildResult{}, err
	}
	if info.IsDir() {
		return BuildResult{}, fmt.Errorf("%s is a directory", path)
	}

	var language Language
	var found bool
	if languageID != "" {
		language, found = LanguageByID(languageID)
		if !found {
			return BuildResult{}, fmt.Errorf("unknown language %q", languageID)
		}
	} else {
		language, found = LanguageForFile(path)
		if !found {
			return BuildResult{}, fmt.Errorf("no language is registered for %s", filepath.Base(path))
		}
	}

	root := a.projectRoot
	outDir, err := os.MkdirTemp("", "akari-build-*")
	if err != nil {
		return BuildResult{}, err
	}
	defer os.RemoveAll(outDir)

	start := now()
	writer := &buildWriter{app: a}

	var exitCode int
	var command string

	switch language.Engine {
	case "brainfuck":
		source, readErr := os.ReadFile(path)
		if readErr != nil {
			return BuildResult{}, readErr
		}
		cc, hasCC := resolveTool("cc|gcc|clang")
		if mode == "build" {
			cPath := filepath.Join(outDir, "program.c")
			if writeErr := os.WriteFile(cPath, []byte(brainfuckToC(string(source))), 0o644); writeErr != nil {
				return BuildResult{}, writeErr
			}
			command = "brainfuck -> C: " + cPath
			writer.Write([]byte("[AKARI] Brainfuck source translated to C at " + cPath + "\n"))
			if hasCC {
				command = shellQuote(cc) + " -O2 -o " + shellQuote(filepath.Join(outDir, "brainfuck")) + " " + shellQuote(cPath)
				exitCode, err = a.executeCommand(command, filepath.Dir(path), writer)
				if err != nil {
					return BuildResult{}, err
				}
			}
		} else {
			command = "brainfuck (built-in interpreter)"
			if hasCC {
				cPath := filepath.Join(outDir, "program.c")
				binary := filepath.Join(outDir, "program")
				if goruntime.GOOS == "windows" {
					binary += ".exe"
				}
				if writeErr := os.WriteFile(cPath, []byte(brainfuckToC(string(source))), 0o644); writeErr != nil {
					return BuildResult{}, writeErr
				}
				command = shellQuote(cc) + " -O2 -o " + shellQuote(binary) + " " + shellQuote(cPath) + " && " + shellQuote(binary)
				exitCode, err = a.executeCommand(command, filepath.Dir(path), writer)
				if err != nil {
					return BuildResult{}, err
				}
			} else {
				writer.Write([]byte("[AKARI] Running Brainfuck with the built-in interpreter\n"))
				if runErr := runBrainfuck(string(source), strings.NewReader(""), writer); runErr != nil {
					writer.Write([]byte("[AKARI] " + runErr.Error() + "\n"))
					exitCode = 1
				}
			}
		}
	case "forth":
		if mode == "build" {
			return BuildResult{}, fmt.Errorf("Forth is interpreted: there is nothing to compile, use Run")
		}
		source, readErr := os.ReadFile(path)
		if readErr != nil {
			return BuildResult{}, readErr
		}
		if gforth, ok := resolveTool("gforth"); ok {
			command = shellQuote(gforth) + " " + shellQuote(path) + " -e bye"
			exitCode, err = a.executeCommand(command, filepath.Dir(path), writer)
			if err != nil {
				return BuildResult{}, err
			}
		} else {
			command = "forth (built-in interpreter)"
			writer.Write([]byte("[AKARI] Running Forth with the built-in interpreter\n"))
			if runErr := runForth(string(source), strings.NewReader(""), writer); runErr != nil {
				writer.Write([]byte("[AKARI] " + runErr.Error() + "\n"))
				exitCode = 1
			}
		}
	default:
		command, err = languageCommand(language, mode, path, outputPath(outDir, path), root)
		if err != nil {
			return BuildResult{}, err
		}
		exitCode, err = a.executeCommand(command, filepath.Dir(path), writer)
		if err != nil {
			return BuildResult{}, err
		}
	}

	result := BuildResult{
		Language:    language.ID,
		Command:     command,
		ExitCode:    exitCode,
		Output:      writer.String(),
		Diagnostics: parseDiagnostics(writer.String(), filepath.Dir(path)),
		DurationMs:  since(start),
	}
	if a.ctx != nil {
		a.emit("build-finished", result)
	}
	return result, nil
}

// executeCommand runs a shell command, streaming its combined output and
// returning the process exit code.
func (a *App) executeCommand(command, dir string, writer *buildWriter) (int, error) {
	writer.Write([]byte("\r\n$ " + command + "\r\n"))
	var cmd *exec.Cmd
	if goruntime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("bash", "-lc", command)
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	cmd.Stdout = writer
	cmd.Stderr = writer

	if err := cmd.Start(); err != nil {
		return 1, err
	}
	a.runMu.Lock()
	a.runCommand = cmd
	a.runMu.Unlock()
	defer func() {
		a.runMu.Lock()
		if a.runCommand == cmd {
			a.runCommand = nil
		}
		a.runMu.Unlock()
	}()

	err := cmd.Wait()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
			if code < 0 {
				code = 1
			}
		} else {
			return 1, err
		}
	}
	return code, nil
}
