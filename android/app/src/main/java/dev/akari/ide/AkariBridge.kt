package dev.akari.ide

import android.content.Context
import android.net.Uri
import android.os.Handler
import android.os.Looper
import android.webkit.JavascriptInterface
import android.webkit.WebView
import androidx.documentfile.provider.DocumentFile
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.util.Locale
import java.util.concurrent.atomic.AtomicLong

/**
 * JavaScript bridge exposed to the React/Monaco frontend as
 * window.akariAndroid. Every call returns a JSON envelope:
 *   {"ok": true, "value": ...}
 *   {"pending": "<id>"}   when the UI must finish the call (folder picker)
 * Adds are resolved by evaluating window.__akariResolve(id, envelope).
 */
class AkariBridge(private val activity: MainActivity, private val webView: WebView) {
    companion object {
        private const val MAX_FILE_BYTES = 5 * 1024 * 1024
        private const val MAX_SEARCH_FILE = 2 * 1024 * 1024
        private const val MAX_SEARCH_MATCHES = 1000
        private val ignoredSearchDirs = setOf(
            ".git", "node_modules", "vendor", "build", "dist", ".idea", ".vscode"
        )
    }

    private val mainHandler = Handler(Looper.getMainLooper())
    private val requestCounter = AtomicLong(1)
    private var pendingId: String? = null
    private var pendingKind: String? = null
    private var projectRoot: String? = null

    @JavascriptInterface
    fun call(method: String, argsJson: String): String {
        return try {
            val args = try { JSONArray(argsJson) } catch (_: Exception) { JSONArray() }
            handle(method, args)
        } catch (error: Throwable) {
            failure(error.message ?: error.javaClass.simpleName)
        }
    }

    private fun handle(method: String, args: JSONArray): String {
        return when (method) {
            "OpenProject" -> requestFolder("project")
            "ChooseExtensionFolder" -> requestFolder("extension")
            "ListDir" -> success(listDir(args.getString(0)))
            "ReadFile" -> success(readFile(args.getString(0)))
            "WriteFile" -> { writeFile(args.getString(0), args.getString(1)); success(null) }
            "CreateFile" -> success(createFile(args.getString(0), args.getString(1)))
            "CreateDirectory" -> success(createDirectory(args.getString(0), args.getString(1)))
            "SearchFiles" -> success(searchFiles(args.getString(0)))
            "GetSettings" -> success(getSettings())
            "SaveSettings" -> { saveSettings(args.getJSONObject(0)); success(null) }
            "ListExtensions" -> success(JSONArray())
            "InstallExtension", "SetExtensionEnabled", "RemoveExtension" ->
                failure("Extensions are managed by the desktop app")
            "GetGitStatus" -> failure("Git is not available in the Android editor")
            "GetGitDiff" -> failure("Git is not available in the Android editor")
            "StageGitFiles" -> failure("Git is not available in the Android editor")
            "CommitGitChanges" -> failure("Git is not available in the Android editor")
            "DetectProject" -> success(detectProject())
            "ListLanguages" -> success(JSONArray())
            "GetToolchains" -> success(JSONObject())
            "StartTerminal", "TerminalWrite", "StopTerminal", "StopRun" -> success(null)
            "RunCommand" -> failure("Running shell commands is not available in the Android editor. Use the desktop app or open the project in Termux.")
            "BuildFile" -> success(buildNotAvailable(args))
            else -> failure("Unknown Android bridge method: $method")
        }
    }

    private fun requestFolder(kind: String): String {
        if (pendingId != null) return failure("A folder picker is already open")
        val id = requestCounter.getAndIncrement().toString()
        pendingId = id
        pendingKind = kind
        activity.requestFolderPicker()
        return JSONObject().put("pending", id).toString()
    }

    /** Called on the UI thread from MainActivity when the SAF picker returns. */
    fun onFolderPicked(uri: Uri?) {
        val id = pendingId ?: return
        val kind = pendingKind
        pendingId = null
        pendingKind = null
        val value: Any = if (uri == null) {
            ""
        } else {
            val text = uri.toString()
            if (kind == "project") {
                projectRoot = text
                activity.getPreferences(Context.MODE_PRIVATE)
                    .edit()
                    .putString("lastProject", text)
                    .apply()
            }
            text
        }
        val envelope = JSONObject().put("ok", true).put("value", value).toString()
        mainHandler.post {
            webView.evaluateJavascript(
                "window.__akariResolve && window.__akariResolve(${JSONObject.quote(id)}, ${JSONObject.quote(envelope)})",
                null
            )
        }
    }

    private fun rootDocument(): DocumentFile {
        val root = projectRoot ?: throw IllegalStateException("Open a project folder first")
        return DocumentFile.fromTreeUri(activity, Uri.parse(root))
            ?: throw IllegalStateException("The selected folder is no longer available")
    }

    private fun relativePath(path: String): String {
        val root = projectRoot ?: throw IllegalStateException("Open a project folder first")
        if (path == root || path.isEmpty()) return ""
        if (!path.startsWith("$root/")) throw IllegalArgumentException("Path is outside the open project")
        return path.substring(root.length + 1).trim('/')
    }

    private fun fullPath(relative: String): String {
        val root = projectRoot ?: throw IllegalStateException("Open a project folder first")
        return if (relative.isEmpty()) root else "$root/${relative.trim('/')}"
    }

    private fun resolve(path: String): DocumentFile {
        var current = rootDocument()
        val relative = relativePath(path)
        if (relative.isEmpty()) return current
        for (segment in relative.split('/')) {
            if (segment.isEmpty() || segment == "." || segment == "..") {
                throw IllegalArgumentException("Invalid path")
            }
            current = current.findFile(segment)
                ?: throw IllegalStateException("Not found: $relative")
        }
        return current
    }

    private fun validName(name: String): String {
        val clean = name.trim()
        if (clean.isEmpty() || clean == "." || clean == ".." || clean.contains('/') || clean.contains('\\')) {
            throw IllegalArgumentException("Invalid file name")
        }
        return clean
    }

    private fun joinRelative(parent: String, name: String): String {
        val cleanParent = parent.trim('/')
        return if (cleanParent.isEmpty()) name else "$cleanParent/$name"
    }

    private fun listDir(path: String): JSONArray {
        val parentPath = relativePath(path)
        val dir = resolve(path)
        if (!dir.isDirectory) throw IllegalStateException("Not a directory")
        val children = (dir.listFiles() ?: emptyArray()).sortedWith(
            compareByDescending<DocumentFile> { it.isDirectory }
                .thenBy { (it.name ?: "").lowercase(Locale.ROOT) }
        )
        val result = JSONArray()
        for (child in children) {
            val name = child.name ?: continue
            result.put(JSONObject()
                .put("name", name)
                .put("path", fullPath(joinRelative(parentPath, name)))
                .put("isDir", child.isDirectory)
                .put("size", if (child.isFile) child.length() else 0L))
        }
        return result
    }

    private fun readFile(path: String): String {
        val file = resolve(path)
        if (!file.isFile) throw IllegalStateException("Not a file")
        if (file.length() > MAX_FILE_BYTES) throw IllegalStateException("File is larger than 5 MB")
        val input = activity.contentResolver.openInputStream(file.uri)
            ?: throw IllegalStateException("Could not open file")
        return input.use { stream ->
            val output = ByteArrayOutputStream()
            val buffer = ByteArray(16 * 1024)
            var total = 0
            while (true) {
                val read = stream.read(buffer)
                if (read < 0) break
                total += read
                if (total > MAX_FILE_BYTES) throw IllegalStateException("File is larger than 5 MB")
                output.write(buffer, 0, read)
            }
            output.toString(Charsets.UTF_8.name())
        }
    }

    private fun writeFile(path: String, content: String) {
        val file = resolve(path)
        if (!file.isFile) throw IllegalStateException("Not a file")
        val output = activity.contentResolver.openOutputStream(file.uri, "wt")
            ?: throw IllegalStateException("Could not open file for writing")
        output.use { it.write(content.toByteArray(Charsets.UTF_8)) }
    }

    @Synchronized
    private fun createFile(parent: String, name: String): String {
        val clean = validName(name)
        val dir = resolve(parent)
        if (!dir.isDirectory) throw IllegalStateException("Parent is not a directory")
        if (dir.findFile(clean) != null) throw IllegalStateException("A file or directory already exists at that path")
        val mime = android.webkit.MimeTypeMap.getSingleton()
            .getMimeTypeFromExtension(clean.substringAfterLast('.', "").lowercase(Locale.ROOT))
            ?: "application/octet-stream"
        val created = dir.createFile(mime, clean)
            ?: throw IllegalStateException("Could not create file")
        return fullPath(joinRelative(relativePath(parent), created.name ?: clean))
    }

    @Synchronized
    private fun createDirectory(parent: String, name: String): String {
        val clean = validName(name)
        val dir = resolve(parent)
        if (!dir.isDirectory) throw IllegalStateException("Parent is not a directory")
        if (dir.findFile(clean) != null) throw IllegalStateException("A file or directory already exists at that path")
        val created = dir.createDirectory(clean)
            ?: throw IllegalStateException("Could not create directory")
        return fullPath(joinRelative(relativePath(parent), created.name ?: clean))
    }

    private fun searchFiles(query: String): JSONArray {
        val needle = query.trim().lowercase(Locale.ROOT)
        if (needle.isEmpty()) throw IllegalArgumentException("Search query is required")
        val results = JSONArray()
        val root = rootDocument()
        searchWalk(root, "", needle, results)
        return results
    }

    private fun searchWalk(dir: DocumentFile, relativeDir: String, needle: String, results: JSONArray) {
        if (results.length() >= MAX_SEARCH_MATCHES) return
        val children = dir.listFiles() ?: return
        for (child in children) {
            if (results.length() >= MAX_SEARCH_MATCHES) return
            val name = child.name ?: continue
            val relative = if (relativeDir.isEmpty()) name else "$relativeDir/$name"
            if (child.isDirectory) {
                if (ignoredSearchDirs.contains(name)) continue
                searchWalk(child, relative, needle, results)
                continue
            }
            if (!child.isFile || child.length() > MAX_SEARCH_FILE) continue
            try {
                val bytes = activity.contentResolver.openInputStream(child.uri)?.use { stream ->
                    val out = ByteArrayOutputStream()
                    val buffer = ByteArray(8 * 1024)
                    var total = 0
                    while (total <= MAX_SEARCH_FILE) {
                        val read = stream.read(buffer)
                        if (read < 0) break
                        out.write(buffer, 0, read)
                        total += read
                    }
                    out.toByteArray()
                } ?: continue
                if (bytes.isEmpty()) continue
                val sample = bytes.take(512)
                if (sample.contains(0.toByte())) continue
                val lines = String(bytes, Charsets.UTF_8).split('\n')
                for ((index, lineText) in lines.withIndex()) {
                    val line = lineText.trimEnd('\r')
                    if (line.lowercase(Locale.ROOT).contains(needle)) {
                        results.put(JSONObject()
                            .put("path", relative)
                            .put("line", index + 1)
                            .put("content", line))
                        if (results.length() >= MAX_SEARCH_MATCHES) return
                    }
                }
            } catch (_: Exception) {
                // Skip unreadable files while searching a SAF tree.
            }
        }
    }

    private fun getSettings(): JSONObject {
        val prefs = activity.getPreferences(Context.MODE_PRIVATE)
        val raw = prefs.getString("settings", null)
        if (raw != null) {
            try {
                return JSONObject(raw)
            } catch (_: Exception) {
                // Fall through to defaults.
            }
        }
        return JSONObject()
            .put("theme", "dark")
            .put("fontSize", 14)
            .put("wordWrap", false)
            .put("minimap", true)
            .put("autoSave", false)
            .put("extensions", JSONObject())
    }

    private fun saveSettings(settings: JSONObject) {
        val theme = settings.optString("theme", "dark")
        if (theme != "dark" && theme != "light") throw IllegalArgumentException("Theme must be dark or light")
        val fontSize = settings.optInt("fontSize", 14)
        if (fontSize < 10 || fontSize > 32) throw IllegalArgumentException("Font size must be between 10 and 32")
        val normalized = JSONObject()
            .put("theme", theme)
            .put("fontSize", fontSize)
            .put("wordWrap", settings.optBoolean("wordWrap", false))
            .put("minimap", settings.optBoolean("minimap", true))
            .put("autoSave", settings.optBoolean("autoSave", false))
            .put("extensions", settings.optJSONObject("extensions") ?: JSONObject())
        activity.getPreferences(Context.MODE_PRIVATE).edit().putString("settings", normalized.toString()).apply()
    }

    private fun detectProject(): String {
        val root = try { rootDocument() } catch (_: Exception) { return "" }
        val names = (root.listFiles() ?: emptyArray()).mapNotNull { it.name }.toSet()
        return when {
            "go.mod" in names -> "go run ."
            "package.json" in names -> "npm run dev"
            "Cargo.toml" in names -> "cargo run"
            "Makefile" in names -> "make"
            "main.py" in names -> "python3 main.py"
            "main.js" in names -> "node main.js"
            else -> ""
        }
    }

    private fun buildNotAvailable(args: JSONArray): JSONObject {
        val language = args.optString(1, "")
        val message = "Building and running code is not supported in the Android WebView shell yet. " +
            "Open the project in the AKARI desktop app (or Termux) to use the installed compiler toolchains for $language."
        try {
            val payload = JSONObject().put("language", language).put("command", "")
                .put("exitCode", 1).put("output", message + "\n")
                .put("diagnostics", JSONArray()).put("durationMs", 0)
            mainHandler.post {
                webView.evaluateJavascript(
                    "window.__akariEvent && window.__akariEvent('terminal-output', ${JSONObject.quote(message + "\\n")})",
                    null
                )
            }
            return payload
        } catch (_: Exception) {
            throw IllegalStateException(message)
        }
    }

    private fun success(value: Any?): String {
        val envelope = JSONObject().put("ok", true)
        envelope.put("value", value ?: JSONObject.NULL)
        return envelope.toString()
    }

    private fun failure(message: String): String {
        return JSONObject().put("ok", false).put("error", message).toString()
    }
}
