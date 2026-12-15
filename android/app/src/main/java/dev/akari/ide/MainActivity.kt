package dev.akari.ide

import android.app.Activity
import android.app.AlertDialog
import android.content.Intent
import android.graphics.Color
import android.graphics.Typeface
import android.net.Uri
import android.os.Bundle
import android.text.InputType
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import androidx.documentfile.provider.DocumentFile
import java.io.ByteArrayOutputStream
import java.io.IOException

class MainActivity : Activity() {
    private val background = Color.rgb(16, 16, 18)
    private val panel = Color.rgb(27, 27, 31)
    private val foreground = Color.rgb(244, 240, 236)
    private val muted = Color.rgb(133, 131, 138)
    private val accent = Color.rgb(217, 54, 62)

    private lateinit var fileList: LinearLayout
    private lateinit var editor: EditText
    private lateinit var editorTitle: TextView
    private lateinit var status: TextView
    private lateinit var editorPane: LinearLayout
    private val folderStack = mutableListOf<DocumentFile>()
    private var currentFolder: DocumentFile? = null
    private var currentFile: DocumentFile? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        buildLayout()
    }

    private fun buildLayout() {
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundColor(background)
            setPadding(dp(12), dp(12), dp(12), dp(8))
        }

        root.addView(TextView(this).apply {
            text = "AKARI IDE"
            textSize = 20f
            setTextColor(foreground)
            typeface = Typeface.DEFAULT_BOLD
            gravity = Gravity.CENTER_VERTICAL
        }, matchWidth(dp(42)))

        val controls = LinearLayout(this).apply { orientation = LinearLayout.HORIZONTAL }
        controls.addView(button("Open folder") { openProjectPicker() })
        controls.addView(button("Up") { navigateUp() })
        controls.addView(button("New file") { promptNewFile() })
        controls.addView(button("Save") { saveFile() })
        root.addView(controls, matchWidth(dp(48)))

        status = TextView(this).apply {
            text = "Open a project folder to start."
            textSize = 12f
            setTextColor(muted)
            setPadding(dp(4), dp(4), dp(4), dp(8))
        }
        root.addView(status, matchWidth(dp(34)))

        fileList = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
        val filesScroll = ScrollView(this).apply {
            addView(fileList)
            isFillViewport = true
        }
        root.addView(filesScroll, LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f
        ))

        editorPane = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            visibility = View.GONE
        }
        editorTitle = TextView(this).apply {
            setTextColor(foreground)
            textSize = 13f
            setPadding(dp(4), dp(8), dp(4), dp(8))
        }
        editorPane.addView(editorTitle, matchWidth(dp(36)))
        editor = EditText(this).apply {
            setTextColor(foreground)
            setHintTextColor(muted)
            setBackgroundColor(panel)
            gravity = Gravity.TOP or Gravity.START
            typeface = Typeface.MONOSPACE
            textSize = 14f
            inputType = InputType.TYPE_CLASS_TEXT or
                InputType.TYPE_TEXT_FLAG_MULTI_LINE or
                InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
            setPadding(dp(10), dp(10), dp(10), dp(10))
            hint = "Edit file contents"
        }
        editorPane.addView(editor, LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f
        ))
        root.addView(editorPane, LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f
        ))

        setContentView(root)
    }

    private fun openProjectPicker() {
        val intent = Intent(Intent.ACTION_OPEN_DOCUMENT_TREE).apply {
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            addFlags(Intent.FLAG_GRANT_WRITE_URI_PERMISSION)
            addFlags(Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION)
        }
        startActivityForResult(intent, REQUEST_PROJECT)
    }

    @Deprecated("Uses the system document-tree picker to retain folder access.")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != REQUEST_PROJECT || resultCode != RESULT_OK) return
        val uri = data?.data ?: return
        val accessFlags = data.flags and
            (Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_WRITE_URI_PERMISSION)
        try {
            contentResolver.takePersistableUriPermission(uri, accessFlags)
        } catch (_: SecurityException) {
            showStatus("Folder permission could not be saved; reopen the folder after restarting.")
        }
        val root = DocumentFile.fromTreeUri(this, uri)
        folderStack.clear()
        if (root != null) folderStack.add(root)
        currentFolder = root
        currentFile = null
        editorPane.visibility = View.GONE
        refreshFiles()
    }

    private fun refreshFiles() {
        val folder = currentFolder
        fileList.removeAllViews()
        if (folder == null) {
            showStatus("Open a project folder to start.")
            return
        }
        showStatus(folder.name ?: "Project")
        val children = try {
            folder.listFiles().sortedWith(compareByDescending<DocumentFile> { it.isDirectory }
                .thenBy { it.name?.lowercase() ?: "" })
        } catch (error: SecurityException) {
            showStatus("Cannot read this folder: ${error.message}")
            return
        }
        for (child in children) {
            val row = TextView(this).apply {
                text = (if (child.isDirectory) "▸  " else "    ") + (child.name ?: "Unnamed")
                textSize = 14f
                setTextColor(foreground)
                setPadding(dp(10), dp(11), dp(10), dp(11))
                isSingleLine = true
                setOnClickListener {
                    if (child.isDirectory) {
                        folderStack.add(child)
                        currentFolder = child
                        currentFile = null
                        refreshFiles()
                    } else {
                        openFile(child)
                    }
                }
            }
            fileList.addView(row, matchWidth(dp(42)))
        }
    }

    private fun openFile(file: DocumentFile) {
        try {
            val stream = contentResolver.openInputStream(file.uri)
                ?: throw IOException("The system could not open this file.")
            val content = stream.use { input ->
                val data = ByteArrayOutputStream()
                val buffer = ByteArray(8192)
                while (true) {
                    val count = input.read(buffer)
                    if (count < 0) break
                    if (data.size() + count > MAX_FILE_BYTES) {
                        throw IOException("Files over 5 MB are not opened.")
                    }

                    private fun navigateUp() {
                        if (folderStack.size > 1) {
                            folderStack.removeAt(folderStack.lastIndex)
                            currentFolder = folderStack.last()
                            currentFile = null
                            editorPane.visibility = View.GONE
                            refreshFiles()
                        }
                    }
                    data.write(buffer, 0, count)
                }
                data.toString(Charsets.UTF_8.name())
            }
            currentFile = file
            editorTitle.text = file.name ?: "Untitled"
            editor.setText(content)
            editorPane.visibility = View.VISIBLE
            showStatus("Editing ${file.name}")
        } catch (error: Exception) {
            showStatus("Could not open file: ${error.message}")
        }
    }

    private fun saveFile() {
        val file = currentFile
        if (file == null) {
            showStatus("Select a file before saving.")
            return
        }
        try {
            val stream = contentResolver.openOutputStream(file.uri, "wt")
                ?: throw IOException("The system could not write this file.")
            stream.bufferedWriter(Charsets.UTF_8).use { it.write(editor.text.toString()) }
            showStatus("Saved ${file.name}")
        } catch (error: Exception) {
            showStatus("Could not save file: ${error.message}")
        }
    }

    private fun promptNewFile() {
        val parent = currentFolder
        if (parent == null) {
            showStatus("Open a project folder first.")
            return
        }
        val input = EditText(this).apply {
            hint = "example.py"
            setSingleLine()
        }
        AlertDialog.Builder(this)
            .setTitle("Create file")
            .setView(input)
            .setNegativeButton("Cancel", null)
            .setPositiveButton("Create") { _, _ ->
                val name = input.text.toString().trim()
                if (name.isBlank() || name.contains('/') || name.contains('\\')) {
                    showStatus("Enter a simple file name.")
                    return@setPositiveButton
                }
                try {
                    val created = parent.createFile("text/plain", name)
                        ?: throw IOException("The system could not create the file.")
                    refreshFiles()
                    openFile(created)
                } catch (error: Exception) {
                    showStatus("Could not create file: ${error.message}")
                }
            }
            .show()
    }

    private fun button(label: String, action: () -> Unit): Button =
        Button(this).apply {
            text = label
            setTextColor(foreground)
            setBackgroundColor(panel)
            setOnClickListener { action() }
        }

    private fun showStatus(message: String) {
        status.text = message
    }

    private fun matchWidth(height: Int) = LinearLayout.LayoutParams(
        ViewGroup.LayoutParams.MATCH_PARENT, height
    )

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()

    companion object {
        private const val REQUEST_PROJECT = 1001
        private const val MAX_FILE_BYTES = 5 * 1024 * 1024
    }
}
