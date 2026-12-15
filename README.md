# AKARI IDE

AKARI IDE is a cross-platform desktop development environment for Windows and
Linux, built with Go, Wails, React, TypeScript, and Monaco Editor.

## Features

- Browse project folders; open and save files in Monaco with multiple tabs.
- Project-wide text search, excluding common dependency/build directories and
  binary files.
- Git status, diff, file staging, branch display, and commits.
- Integrated terminal and explicit command execution. Project scripts are
  never run automatically on open.
- Go, Python, Node.js/npm, TypeScript, Rust, Java, Kotlin/Gradle, Dart/Flutter,
  CMake, Ruby, and PHP run-command detection where a recognizable project
  marker is present. Commands can also be entered manually.
- Monaco syntax highlighting for Go, Python, JavaScript/TypeScript, Java,
  Kotlin, Dart, C/C++, C#, Rust, PHP, Ruby, Swift, Scala, Lua, Perl, R, SQL,
  shell, PowerShell, HTML, CSS/SCSS, JSON, YAML, TOML/INI, XML, Dockerfiles,
  Makefiles, and Markdown.
- Dark/light theme, editor font size, word wrap, minimap, and optional
  debounced auto-save. Preferences are stored in the user's config directory.
- Local extension package discovery, installation, enable/disable, and removal.

Extensions are installed disabled and are **not executed** by this MVP. Enabling
an extension only records its state; an isolated extension runtime and
permission model are not yet implemented. Inspect third-party files before
installing them.

## Supported platforms and packages

GitHub Actions builds Windows x64 and Linux x64 packages:

- Windows: portable `akari-ide-windows-x64.zip` (EXE plus README) and the
  `akari-ide-windows-x64-setup.exe` NSIS installer.
- Linux: AppImage, DEB, and RPM.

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
- Language highlighting does not imply LSP diagnostics, completion, or
  debugging. LSP/DAP, the Marketplace, an isolated extension runtime, and
  project-wide workspace restoration are not implemented yet.
- Extensions are not sandboxed and must not be trusted as executable add-ons.
- The repository ships a simple original geometric AKARI mark. Character art
  is not bundled as the application icon.

See [docs/FEATURE_STATUS.md](docs/FEATURE_STATUS.md) for implementation status
and [`.github/workflows/build.yml`](.github/workflows/build.yml) for packaging
details.
