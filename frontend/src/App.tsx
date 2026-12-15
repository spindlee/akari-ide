import { useEffect, useRef, useState, type ComponentProps } from 'react'
import Editor from '@monaco-editor/react'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import './App.css'
import {
  OpenProject, ListDir, ReadFile, WriteFile, CreateFile, CreateDirectory, StartTerminal,
  TerminalWrite, StopTerminal, RunCommand, StopRun, DetectProject, SearchFiles,
  GetGitStatus, GetGitDiff, StageGitFiles, CommitGitChanges, GetSettings, SaveSettings,
  ListExtensions, ChooseExtensionFolder, InstallExtension, SetExtensionEnabled, RemoveExtension
} from '../wailsjs/go/main/App'
import { EventsOn } from '../wailsjs/runtime/runtime'

type FileEntry = {
  name: string
  path: string
  isDir: boolean
  size: number
}

type Tab = {
  path: string
  name: string
  content: string
  dirty: boolean
}

type GitFile = { path: string, status: string }
type GitState = { root: string, branch: string, files: GitFile[] }
type SearchMatch = { path: string, line: number, content: string }
type Extension = { id: string, name: string, version: string, description: string, enabled: boolean }
type Settings = { theme: 'dark' | 'light', fontSize: number, wordWrap: boolean, minimap: boolean, autoSave: boolean, extensions: Record<string, boolean> }
type MonacoEditorInstance = Parameters<NonNullable<ComponentProps<typeof Editor>['onMount']>>[0]

function languageForFile(name: string) {
  const ext = name.split('.').pop()?.toLowerCase()
  const languages: Record<string, string> = {
    go: 'go', ts: 'typescript', tsx: 'typescript', mts: 'typescript', cts: 'typescript',
    js: 'javascript', jsx: 'javascript', mjs: 'javascript', cjs: 'javascript',
    py: 'python', pyw: 'python', java: 'java', kt: 'kotlin', kts: 'kotlin', dart: 'dart',
    c: 'c', h: 'c', cpp: 'cpp', cc: 'cpp', cxx: 'cpp', hpp: 'cpp', hxx: 'cpp',
    cs: 'csharp', rs: 'rust', php: 'php', html: 'html', htm: 'html', css: 'css',
    scss: 'scss', less: 'less', json: 'json', jsonc: 'json', yaml: 'yaml', yml: 'yaml',
    md: 'markdown', mdx: 'markdown', sql: 'sql', xml: 'xml', svg: 'xml', xhtml: 'xml',
    sh: 'shell', bash: 'shell', zsh: 'shell', ps1: 'powershell', psm1: 'powershell',
    rb: 'ruby', r: 'r', lua: 'lua', pl: 'perl', swift: 'swift', scala: 'scala',
    toml: 'ini', ini: 'ini', conf: 'ini', dockerfile: 'dockerfile', makefile: 'makefile'
  }
  if (name.toLowerCase() === 'dockerfile') return 'dockerfile'
  if (name.toLowerCase() === 'makefile') return 'makefile'
  return languages[ext || ''] || 'plaintext'
}

function FileTree({ entries, depth = 0, onOpen }: { entries: FileEntry[], depth?: number, onOpen: (entry: FileEntry) => void }) {
  const [openDirs, setOpenDirs] = useState<Record<string, FileEntry[]>>({})
  const [loading, setLoading] = useState<Record<string, boolean>>({})

  async function toggle(entry: FileEntry) {
    if (openDirs[entry.path]) {
      const next = { ...openDirs }
      delete next[entry.path]
      setOpenDirs(next)
      return
    }
    setLoading(v => ({ ...v, [entry.path]: true }))
    try {
      const children = await ListDir(entry.path)
      setOpenDirs(v => ({ ...v, [entry.path]: children }))
    } finally {
      setLoading(v => ({ ...v, [entry.path]: false }))
    }
  }

  return (
    <div>
      {entries.map(entry => (
        <div key={entry.path}>
          <button
            className="tree-row"
            style={{ paddingLeft: 10 + depth * 14 }}
            onClick={() => entry.isDir ? toggle(entry) : onOpen(entry)}
            title={entry.path}
          >
            <span className="tree-icon">{entry.isDir ? (openDirs[entry.path] ? '⌄' : '›') : '·'}</span>
            <span>{entry.name}</span>
          </button>
          {loading[entry.path] && <div className="tree-loading" style={{ paddingLeft: 28 + depth * 14 }}>Loading…</div>}
          {openDirs[entry.path] && (
            <FileTree entries={openDirs[entry.path]} depth={depth + 1} onOpen={onOpen} />
          )}
        </div>
      ))}
    </div>
  )
}

function App() {
  const [project, setProject] = useState('')
  const [entries, setEntries] = useState<FileEntry[]>([])
  const [tabs, setTabs] = useState<Tab[]>([])
  const [activePath, setActivePath] = useState('')
  const [status, setStatus] = useState('Ready')
  const [command, setCommand] = useState('')
  const [activity, setActivity] = useState('explorer')
  const [settings, setSettings] = useState<Settings>({
    theme: 'dark', fontSize: 14, wordWrap: false, minimap: true, autoSave: false, extensions: {}
  })
  const [settingsLoaded, setSettingsLoaded] = useState(false)
  const [searchQuery, setSearchQuery] = useState('')
  const [searchMatches, setSearchMatches] = useState<SearchMatch[]>([])
  const [gitState, setGitState] = useState<GitState | null>(null)
  const [gitDiff, setGitDiff] = useState('')
  const [gitDiffPath, setGitDiffPath] = useState('')
  const [gitCommitMessage, setGitCommitMessage] = useState('')
  const [extensions, setExtensions] = useState<Extension[]>([])
  const terminalHost = useRef<HTMLDivElement>(null)
  const terminal = useRef<Terminal | null>(null)
  const fitAddon = useRef<FitAddon | null>(null)
  const editorRef = useRef<MonacoEditorInstance | null>(null)

  const activeTab = tabs.find(tab => tab.path === activePath)
  const theme = settings.theme

  useEffect(() => {
    GetSettings().then(value => {
      setSettings(value as Settings)
      setSettingsLoaded(true)
    }).catch(err => {
      setStatus(`Could not load settings: ${String(err)}`)
      setSettingsLoaded(true)
    })
  }, [])

  useEffect(() => {
    if (!settingsLoaded) return
    const timer = window.setTimeout(() => {
      SaveSettings(settings).catch(err => setStatus(`Could not save settings: ${String(err)}`))
    }, 250)
    return () => window.clearTimeout(timer)
  }, [settings, settingsLoaded])

  useEffect(() => {
    if (!settingsLoaded || !settings.autoSave) return
    const dirty = tabs.filter(tab => tab.dirty)
    if (!dirty.length) return
    const timer = window.setTimeout(() => {
      dirty.forEach(tab => {
        WriteFile(tab.path, tab.content).then(() => {
          setTabs(current => current.map(item =>
            item.path === tab.path && item.content === tab.content ? { ...item, dirty: false } : item
          ))
        }).catch(err => setStatus(`Auto-save failed: ${String(err)}`))
      })
    }, 800)
    return () => window.clearTimeout(timer)
  }, [tabs, settings.autoSave, settingsLoaded])

  useEffect(() => {
    const xterm = new Terminal({
      cursorBlink: true,
      fontFamily: '"Cascadia Code", "JetBrains Mono", monospace',
      fontSize: 13,
      theme: theme === 'dark'
        ? { background: '#111114', foreground: '#f4f0ec', cursor: '#f04b4f', selectionBackground: '#d9363e55' }
        : { background: '#f8f6f2', foreground: '#18181b', cursor: '#d9363e', selectionBackground: '#d9363e55' }
    })
    const fit = new FitAddon()
    xterm.loadAddon(fit)
    if (terminalHost.current) {
      xterm.open(terminalHost.current)
      fit.fit()
      terminal.current = xterm
      fitAddon.current = fit
    }
    xterm.onData(data => TerminalWrite(data).catch(() => undefined))
    const offOutput = EventsOn('terminal-output', (data: string) => xterm.write(data))
    const offExited = EventsOn('terminal-exited', () => xterm.writeln('\r\n[AKARI] Terminal process exited'))
    const offRun = EventsOn('run-exited', (code: number) => setStatus(code === 0 ? 'Run completed' : 'Run failed'))
    const resize = () => fit.fit()
    window.addEventListener('resize', resize)
    return () => {
      offOutput()
      offExited()
      offRun()
      window.removeEventListener('resize', resize)
      xterm.dispose()
    }
  }, [theme])

  async function refresh(path = project) {
    if (!path) return
    try {
      setEntries(await ListDir(path))
    } catch (err) {
      setStatus(String(err))
    }
  }

  async function openProject() {
    const path = await OpenProject()
    if (!path) return
    setProject(path)
    setStatus(path)
    await refresh(path)
    await StartTerminal(path).catch(err => setStatus(String(err)))
    await refreshGit()
  }

  async function openFile(entry: FileEntry) {
    if (entry.isDir) return
    const existing = tabs.find(tab => tab.path === entry.path)
    if (existing) {
      setActivePath(entry.path)
      return
    }
    try {
      const content = await ReadFile(entry.path)
      setTabs(current => [...current, { path: entry.path, name: entry.name, content, dirty: false }])
      setActivePath(entry.path)
      setStatus(entry.path)
    } catch (err) {
      setStatus(String(err))
    }
  }

  async function saveActive() {
    if (!activeTab) return
    try {
      await WriteFile(activeTab.path, activeTab.content)
      setTabs(current => current.map(tab => tab.path === activeTab.path ? { ...tab, dirty: false } : tab))
      setStatus(`Saved ${activeTab.path}`)
    } catch (err) {
      setStatus(String(err))
    }
  }

  async function createFile() {
    if (!project) return
    const name = window.prompt('New file name')
    if (!name) return
    try {
      const path = await CreateFile(project, name)
      await refresh(project)
      await openFile({ name: name.split(/[\\/]/).pop() || name, path, isDir: false, size: 0 })
    } catch (err) {
      setStatus(String(err))
    }
  }

  async function createFolder() {
    if (!project) return
    const name = window.prompt('New folder name')
    if (!name) return
    try {
      await CreateDirectory(project, name)
      await refresh(project)
    } catch (err) {
      setStatus(String(err))
    }
  }

  async function runProject() {
    if (!project) {
      setStatus('Open a project first')
      return
    }
    const detected = command.trim() || await DetectProject(project)
    if (!detected) {
      setStatus('No supported project command detected; enter a command to run it explicitly')
      return
    }
    setCommand(detected)
    setStatus(`Running: ${detected}`)
    try {
      await RunCommand(detected, project)
    } catch (err) {
      setStatus(String(err))
    }
  }

  function closeTab(path: string) {
    const tab = tabs.find(item => item.path === path)
    if (tab?.dirty && !window.confirm(`Close unsaved file ${tab.name}?`)) return
    const remaining = tabs.filter(item => item.path !== path)
    setTabs(remaining)
    if (activePath === path) setActivePath(remaining.at(-1)?.path || '')
  }

  function updateSetting<K extends keyof Settings>(key: K, value: Settings[K]) {
    setSettings(current => ({ ...current, [key]: value }))
  }

  async function searchProject() {
    try {
      setSearchMatches(await SearchFiles(searchQuery))
      setStatus('Search complete')
    } catch (err) {
      setSearchMatches([])
      setStatus(`Search failed: ${String(err)}`)
    }
  }

  async function openMatch(match: SearchMatch) {
    const path = `${project}/${match.path}`
    await openFile({ name: match.path.split(/[\\/]/).pop() || match.path, path, isDir: false, size: 0 })
    window.setTimeout(() => editorRef.current?.revealLineInCenter(match.line), 100)
  }

  async function refreshGit() {
    if (!project) {
      setGitState(null)
      return
    }
    try {
      setGitState(await GetGitStatus())
    } catch (err) {
      setGitState(null)
      setStatus(`Git unavailable: ${String(err)}`)
    }
  }

  async function showGitDiff(file: GitFile) {
    const staged = file.status[0] !== ' ' && file.status[0] !== '?'
    try {
      setGitDiff(await GetGitDiff(file.path, staged))
      setGitDiffPath(file.path)
    } catch (err) {
      setStatus(`Could not read diff: ${String(err)}`)
    }
  }

  async function stageGitFile(file: GitFile) {
    try {
      await StageGitFiles([file.path])
      await refreshGit()
      setStatus(`Staged ${file.path}`)
    } catch (err) {
      setStatus(`Could not stage file: ${String(err)}`)
    }
  }

  async function commitGitChanges() {
    if (!gitCommitMessage.trim()) {
      setStatus('Enter a commit message')
      return
    }
    try {
      await CommitGitChanges(gitCommitMessage)
      setGitCommitMessage('')
      setGitDiff('')
      setStatus('Commit created')
      await refreshGit()
    } catch (err) {
      setStatus(`Commit failed: ${String(err)}`)
    }
  }

  async function refreshExtensions() {
    try {
      setExtensions(await ListExtensions())
    } catch (err) {
      setStatus(`Could not list extensions: ${String(err)}`)
    }
  }

  async function installExtension() {
    try {
      const path = await ChooseExtensionFolder()
      if (!path) return
      await InstallExtension(path)
      await refreshExtensions()
      setStatus('Extension installed disabled; review it before enabling')
    } catch (err) {
      setStatus(`Extension install failed: ${String(err)}`)
    }
  }

  async function toggleExtension(extension: Extension) {
    try {
      await SetExtensionEnabled(extension.id, !extension.enabled)
      await refreshExtensions()
    } catch (err) {
      setStatus(`Could not update extension: ${String(err)}`)
    }
  }

  async function uninstallExtension(extension: Extension) {
    if (!window.confirm(`Remove extension "${extension.name}" from this computer?`)) return
    try {
      await RemoveExtension(extension.id)
      await refreshExtensions()
    } catch (err) {
      setStatus(`Could not remove extension: ${String(err)}`)
    }
  }

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
        event.preventDefault()
        saveActive()
      }
      if ((event.ctrlKey || event.metaKey) && event.key === '`') {
        event.preventDefault()
        fitAddon.current?.fit()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  })

  return (
    <div className={`akari app-theme-${theme}`}>
      <header className="titlebar">
        <div className="brand"><span className="brand-mark">A</span><strong>AKARI</strong></div>
        <div className="project-name">{project ? project.split(/[\\/]/).pop() : 'No project open'}</div>
        <nav className="menubar">
          <button onClick={openProject}>File</button>
          <button onClick={() => setActivity('explorer')}>View</button>
          <button onClick={runProject}>Run</button>
          <button onClick={saveActive}>Save</button>
          <button onClick={() => updateSetting('theme', theme === 'dark' ? 'light' : 'dark')}>{theme === 'dark' ? 'Light' : 'Dark'}</button>
        </nav>
      </header>

      <main className="workspace">
        <aside className="activitybar">
          <button className={activity === 'explorer' ? 'active' : ''} onClick={() => setActivity('explorer')} title="Explorer">▦</button>
          <button className={activity === 'search' ? 'active' : ''} onClick={() => setActivity('search')} title="Search">⌕</button>
          <button className={activity === 'git' ? 'active' : ''} onClick={() => { setActivity('git'); refreshGit() }} title="Source Control">⑂</button>
          <button className={activity === 'extensions' ? 'active' : ''} onClick={() => { setActivity('extensions'); refreshExtensions() }} title="Extensions">◫</button>
          <button className={activity === 'settings' ? 'active' : ''} onClick={() => setActivity('settings')} title="Settings">⚙</button>
        </aside>

        <aside className="sidebar">
          <div className="sidebar-heading">
            <span>{activity === 'explorer' ? 'EXPLORER' : activity.toUpperCase()}</span>
            {activity === 'explorer' && <div><button title="New file" onClick={createFile}>＋</button><button title="New folder" onClick={createFolder}>▱</button><button title="Refresh" onClick={() => refresh()}>↻</button></div>}
          </div>
          {activity === 'explorer' && (
            project
              ? <FileTree entries={entries} onOpen={openFile} />
              : <button className="open-project" onClick={openProject}>Open Folder</button>
          )}
          {activity === 'search' && (
            <div className="sidebar-content">
              <form className="search-form" onSubmit={event => { event.preventDefault(); searchProject() }}>
                <input value={searchQuery} onChange={event => setSearchQuery(event.target.value)} placeholder="Search in project" />
                <button type="submit" disabled={!project || !searchQuery.trim()}>Search</button>
              </form>
              {searchMatches.length === 0 && <div className="planned-state">{project ? 'Search text in project files. Skips dependencies and build output.' : 'Open a project to search.'}</div>}
              {searchMatches.map((match, index) => (
                <button className="search-result" key={`${match.path}:${match.line}:${index}`} onClick={() => openMatch(match)}>
                  <strong>{match.path}:{match.line}</strong><span>{match.content.trim()}</span>
                </button>
              ))}
              {searchMatches.length === 1000 && <div className="planned-state">Showing the first 1000 matches.</div>}
            </div>
          )}
          {activity === 'git' && (
            <div className="sidebar-content">
              <div className="git-summary">
                <span>{gitState ? `Branch: ${gitState.branch || '(detached HEAD)'}` : 'No Git repository'}</span>
                <button onClick={refreshGit} title="Refresh Git status">↻</button>
              </div>
              {!gitState && <div className="planned-state">{project ? 'Git is unavailable or this folder is not a repository.' : 'Open a Git project first.'}</div>}
              {gitState?.files.map(file => (
                <div className="git-file" key={file.path}>
                  <button className="git-file-name" onClick={() => showGitDiff(file)} title={file.path}>
                    <span>{file.status}</span>{file.path}
                  </button>
                  <button onClick={() => stageGitFile(file)} title="Stage file">＋</button>
                </div>
              ))}
              {gitState && gitState.files.length === 0 && <div className="planned-state">Working tree clean.</div>}
              {gitState && (
                <form className="commit-form" onSubmit={event => { event.preventDefault(); commitGitChanges() }}>
                  <input value={gitCommitMessage} onChange={event => setGitCommitMessage(event.target.value)} placeholder="Commit message" />
                  <button type="submit" disabled={!gitCommitMessage.trim()}>Commit staged</button>
                </form>
              )}
              {gitDiffPath && <div className="diff-view"><strong>{gitDiffPath}</strong><pre>{gitDiff || 'No unstaged changes (new files must be staged to preview).'}</pre></div>}
            </div>
          )}
          {activity === 'extensions' && (
            <div className="sidebar-content">
              <div className="extension-toolbar"><button onClick={installExtension}>Install from folder…</button><button onClick={refreshExtensions}>↻</button></div>
              <div className="planned-state">Extensions are stored locally and are not executed by this MVP. Inspect extension files before trusting them.</div>
              {extensions.map(extension => (
                <div className="extension-card" key={extension.id}>
                  <strong>{extension.name} <small>{extension.version}</small></strong>
                  <span>{extension.description}</span>
                  <code>{extension.id}</code>
                  <div>
                    <button onClick={() => toggleExtension(extension)}>{extension.enabled ? 'Disable' : 'Enable'}</button>
                    <button onClick={() => uninstallExtension(extension)}>Remove</button>
                  </div>
                </div>
              ))}
              {extensions.length === 0 && <div className="planned-state">No local extensions installed.</div>}
            </div>
          )}
          {activity === 'settings' && (
            <div className="sidebar-content settings-form">
              <label>Theme
                <select value={settings.theme} onChange={event => updateSetting('theme', event.target.value as Settings['theme'])}>
                  <option value="dark">Dark</option><option value="light">Light</option>
                </select>
              </label>
              <label>Editor font size <span>{settings.fontSize}px</span>
                <input type="range" min="10" max="32" value={settings.fontSize} onChange={event => updateSetting('fontSize', Number(event.target.value))} />
              </label>
              <label className="check-setting"><input type="checkbox" checked={settings.wordWrap} onChange={event => updateSetting('wordWrap', event.target.checked)} /> Word wrap</label>
              <label className="check-setting"><input type="checkbox" checked={settings.minimap} onChange={event => updateSetting('minimap', event.target.checked)} /> Editor minimap</label>
              <label className="check-setting"><input type="checkbox" checked={settings.autoSave} onChange={event => updateSetting('autoSave', event.target.checked)} /> Auto-save after 800 ms</label>
              <div className="planned-state">Preferences are saved in your user configuration directory.</div>
            </div>
          )}
        </aside>

        <section className="editor-area">
          <div className="tabs">
            {tabs.map(tab => (
              <button key={tab.path} className={`tab ${tab.path === activePath ? 'active' : ''}`} onClick={() => setActivePath(tab.path)}>
                <span>{tab.name}{tab.dirty ? ' •' : ''}</span>
                <span className="tab-close" onClick={event => { event.stopPropagation(); closeTab(tab.path) }}>×</span>
              </button>
            ))}
          </div>
          {activeTab ? (
            <Editor
              height="calc(100% - 34px)"
              theme={theme === 'dark' ? 'vs-dark' : 'vs'}
              language={languageForFile(activeTab.name)}
              value={activeTab.content}
              onMount={editor => { editorRef.current = editor }}
              onChange={value => setTabs(current => current.map(tab =>
                tab.path === activeTab.path ? { ...tab, content: value ?? '', dirty: value !== tab.content } : tab
              ))}
              options={{ minimap: { enabled: settings.minimap }, fontSize: settings.fontSize, automaticLayout: true, wordWrap: settings.wordWrap ? 'on' : 'off', folding: true }}
            />
          ) : (
            <div className="empty-editor">
              <div className="empty-mark">A</div>
              <h1>AKARI IDE</h1>
              <p>Open a project to begin.</p>
              <button onClick={openProject}>Open Folder</button>
            </div>
          )}
        </section>
      </main>

      <section className="bottom-panel">
        <div className="panel-header">
          <div><button className="active">TERMINAL</button><button onClick={() => setStatus('Problems panel is planned')}>PROBLEMS</button><button onClick={() => setStatus('Output panel is planned')}>OUTPUT</button></div>
          <div className="run-controls">
            <input value={command} onChange={event => setCommand(event.target.value)} placeholder="Command (go run .)" onKeyDown={event => event.key === 'Enter' && runProject()} />
            <button onClick={runProject} title="Run">▶</button>
            <button onClick={() => { StopRun(); StopTerminal(); }} title="Stop">■</button>
          </div>
        </div>
        <div className="terminal-host" ref={terminalHost} />
      </section>

      <footer className="statusbar">
        <span>{gitState ? `⑂ ${gitState.branch || 'detached'}` : project ? 'No repository' : 'No project'}</span>
        <span className="status-message">{status}</span>
        <span>{activeTab ? languageForFile(activeTab.name) : 'Plain Text'}</span>
        <span>UTF-8</span>
        <span>LF</span>
      </footer>
    </div>
  )
}

export default App
