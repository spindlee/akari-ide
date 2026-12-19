# AKARI IDE

AKARI IDE is a cross-platform desktop development environment for Windows and
Linux, built with Go, Wails, React, TypeScript, and Monaco Editor.

## Features

- Browse project folders; open and save files in Monaco with multiple tabs.
- About 95 language modes, including C, C++, Rust, Go, Forth, Brainfuck,
  Python, JavaScript/TypeScript, Java, Kotlin, C#, SQL, shell, HTML/CSS/JSON
  and many more. Languages without a built-in Monaco mode get local Monarch
  tokenizers, so highlighting works offline on desktop and Android.
- Real compiler/run pipeline for each registered language: **Build** compiles
  and **Run** executes a file through the configured toolchain, streams output
  to the terminal/output panel, and shows parsed compiler diagnostics in the
  Problems panel with click-to-jump. For example C/C++ use `cc`/`c++`,
  Rust uses `rustc`, Go uses `go`, and Java uses `javac`/`java`.
- Built-in engines for Brainfuck (transpiled to C when a C compiler is present,
  with a Go interpreter fallback) and Forth (uses `gforth` when installed, with
  a compact built-in VM covering core words, definitions, conditionals, loops,
  variables and I/O otherwise).
- Toolchain detection per language (shown in the Languages sidebar), a
  language selector in the status bar, Ctrl/Cmd+Enter to run and
  Ctrl/Cmd+Shift+B to build.
- Project-wide text search, excluding common dependency/build directories and
  binary files.
- Git status, diff, file staging, branch display, and commits.
- Integrated terminal and explicit command execution. Project scripts are
  never run automatically on open.
- Marker-based project run-command detection for Go, Python, Node.js/npm,
  TypeScript, Rust, Java, Kotlin/Gradle, Dart/Flutter, CMake, Make, Ruby, PHP
  and more. Project scripts are never run automatically on open; commands are
  only executed on explicit user action.
- Dark/light theme, editor font size, word wrap, minimap, and optional
  debounced auto-save. Preferences are stored in the user's config directory.
- Local extension package discovery, installation, enable/disable, and removal.

Extensions are installed disabled and are **not executed** by this MVP. Enabling
an extension only records its state; an isolated extension runtime and
permission model are not yet implemented. Inspect third-party files before
installing them.

## Supported platforms and packages

GitHub Actions builds Windows x64, Linux x64, and Android packages:

- Windows: portable `akari-ide-windows-x64.zip` (EXE plus README) and the
  `akari-ide-windows-x64-setup.exe` NSIS installer.
- Linux: AppImage, DEB, and RPM.
- Android: debug APK built as the `akari-ide-android` workflow artifact (and
  included in tagged releases). The Android shell packages the same Vite +
  Monaco frontend in a native Kotlin WebView with SAF file access; compiler
  execution/Git/terminal remain desktop features for now. See
  [`android/README.md`](android/README.md).

Create and push a version tag such as `v0.2.0` to build these packages and
publish them as a GitHub Release. Pushes to `main` and pull requests run the
same platform build jobs and upload downloadable workflow artifacts.

The Linux packages require GTK 3 and WebKitGTK 4.1 at runtime; the AppImage
does not bundle these system libraries. The Windows installer embeds the
WebView2 runtime bootstrapper. Linux ARM builds are supported locally when GTK 3 and
WebKitGTK 4.1 development files are installed.

## Run from source

Requirements: Go (version from `go.mod`), Node.js 22+, npm, GTK 3 development
files, and WebKitGTK 4.1 development files on Linux.

```sh
npm --prefix frontend ci
wails dev
```

Build a Linux ARM desktop binary:

```sh
npm --prefix frontend ci
wails build -tags webkit2_41
```

## Tests

```sh
go test ./...
npm --prefix frontend ci
npm --prefix frontend run build
```

The GitHub Actions workflow additionally compiles the Windows target and
packages Linux x64 releases.

## Extension package format

An extension folder must contain an `extension.json` file:

```json
{
  "id": "author.example-tool",
  "name": "Example Tool",
  "version": "1.0.0",
  "description": "An example local extension"
}
```

IDs use lowercase letters, digits, dots, underscores, and hyphens (maximum 64
characters). Local installs are limited to 50 MB and reject symbolic links.
The current UI treats extensions as metadata/content only.

## Security and current limitations

- Opening a folder does not execute its scripts. Run commands require an
  explicit user action.
- Git actions call the Git executable with separate arguments; commits include
  only files the user staged.
- Search caps its result count and file sizes and skips common generated
  directories.
- Language compilation does not imply LSP completion or debugging: Build/Run
  invoke the real CLI toolchains and parse compiler diagnostics, but language
  servers, completion and DAP debugging are still planned.
- On Android, editing/highlighting/search work offline over SAF storage, but
  running compilers, Git, shell commands and extensions are not available in
  the WebView shell yet; use the desktop app for those.
- Extensions are not sandboxed and must not be trusted as executable add-ons.
- The repository ships a simple original geometric AKARI mark. Character art
  is not bundled as the application icon.

See [docs/FEATURE_STATUS.md](docs/FEATURE_STATUS.md) for implementation status
and [`.github/workflows/build.yml`](.github/workflows/build.yml) for packaging
details.
