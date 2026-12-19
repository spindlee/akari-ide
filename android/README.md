# AKARI IDE for Android

The Android app is a native Kotlin WebView shell around the same React +
Monaco frontend used by the desktop application. The frontend is built once by
Vite into `frontend/dist` and packaged into the APK as Android assets, so the
editor and every syntax highlighter work offline without a CDN.

The WebView loads `https://appassets.androidplatform.net/assets/index.html`
through `androidx.webkit.WebViewAssetLoader`. A JavaScript bridge
(`window.akariAndroid`) exposes the backend API used by the frontend:

- Project folders are opened with Android's Storage Access Framework
  (`ACTION_OPEN_DOCUMENT_TREE`) and accessed through `DocumentFile`; the app
  does not request broad storage permissions.
- Browse, create, read and save text files; project-wide text search.
- Settings (theme, font size, wrap, minimap, auto-save) are stored in shared
  preferences.
- The terminal/command runner, Git, extensions and external compiler
  toolchains are desktop features. On Android the editor reports that clearly
  instead of pretending to compile. Running real compilers from the app would
  require bundling toolchains or executing commands through Termux with a
  permission handshake.

## Build

Requires JDK 17, Android SDK Platform 35, and Gradle 8.9. Build the frontend
first so `frontend/dist` exists:

```sh
npm --prefix frontend ci
npm --prefix frontend run build
cd android
gradle :app:assembleDebug
```

The debug APK is written to
`android/app/build/outputs/apk/debug/app-debug.apk`. GitHub Actions builds this
APK in the `android` job and publishes it as the `akari-ide-android` artifact
(and attaches it to tagged releases).
