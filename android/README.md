# AKARI IDE for Android

The Android app is a native Kotlin application, separate from the Wails desktop
shell. Its first milestone uses Android's Storage Access Framework to browse a
user-selected folder and edit/save text files. It does not get broad storage
access.

The Android MVP does not yet include a code terminal, language servers, Git, or
Monaco. The desktop app remains the full-featured target; Android execution and
build tools are planned rather than simulated.

## Build

Requires JDK 17, Android SDK Platform 35, and Gradle 8.9.

```sh
cd android
gradle :app:assembleDebug
```

The debug APK is written to `app/build/outputs/apk/debug/app-debug.apk`.
GitHub Actions builds this APK and publishes it as a workflow artifact.
