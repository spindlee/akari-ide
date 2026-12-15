# AKARI IDE

AKARI IDE is a desktop development environment built with Wails, Go, React,
TypeScript, and Monaco Editor, with a separate native Android MVP.

## Status

Implemented and tested on Linux ARM:
- open project folders and browse directories
- create files and directories; edit/save text files
- Monaco syntax editor, file tabs, and unsaved-change indicators
- Bash PTY terminal and process stop controls
- explicit Go, Python, and npm project commands
- dark/light themes

The Android Kotlin MVP uses Android's Storage Access Framework to browse
user-selected folders and edit/save text files. It does not yet include a
terminal, language services, or code execution.

Planned desktop features include full LSP/DAP integrations, Git, extensions,
Marketplace/registry, and the developer portal.

GitHub Actions successfully built the Windows x64 desktop app, Linux x64
AppImage/DEB/RPM packages, and Android debug APK. The workflow artifacts are
available from the repository's Actions page. The Android APK is debug-signed,
not a production release; runtime testing on a physical Android device remains
to be done.

## Run locally

Requirements: Go, Node.js, npm, GTK 3, and WebKitGTK 4.1.

```sh
wails dev
```

## Build

```sh
wails build -tags webkit2_41
```

On Linux ARM with WebKitGTK 4.1, the binary is written to `build/bin/akari-ide`.
Android build instructions are in [android/README.md](android/README.md).
Linux packages require GTK 3 and WebKitGTK 4.1 runtime libraries. The AppImage
does not bundle those platform libraries.

## Test

```sh
go test ./...
npm --prefix frontend run build
```
