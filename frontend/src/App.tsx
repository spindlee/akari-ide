import { useEffect, useRef, useState } from 'react'
import Editor from '@monaco-editor/react'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import './App.css'
import { OpenProject, ListDir, ReadFile, WriteFile, CreateFile, CreateDirectory, StartTerminal, TerminalWrite, StopTerminal, RunCommand, StopRun, DetectProject } from '../wailsjs/go/main/App'
import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime'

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

function languageForFile(name: string) {
  const ext = name.split('.').pop()?.toLowerCase()
  const languages: Record<string, string> = {
    go: 'go', ts: 'typescript', tsx: 'typescript', js: 'javascript', jsx: 'javascript',
    py: 'python', java: 'java', kt: 'kotlin', dart: 'dart', c: 'c', h: 'c',
    cpp: 'cpp', hpp: 'cpp', cs: 'csharp', rs: 'rust', php: 'php', html: 'html',
    css: 'css', json: 'json', yaml: 'yaml', yml: 'yaml', md: 'markdown', sql: 'sql'
  }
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
  const [theme, setTheme] = useState<'dark' | 'light'>('dark')
  const [activity, setActivity] = useState('explorer')
  const terminalHost = useRef<HTMLDivElement>(null)
  const terminal = useRef<Terminal | null>(null)
  const fitAddon = useRef<FitAddon | null>(null)

  const activeTab = tabs.find(tab => tab.path === activePath)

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
      setStatus('No Go, Python, or npm project command detected')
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
          <button onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}>{theme === 'dark' ? 'Light' : 'Dark'}</button>
        </nav>
      </header>

      <main className="workspace">
        <aside className="activitybar">
          <button className={activity === 'explorer' ? 'active' : ''} onClick={() => setActivity('explorer')} title="Explorer">▦</button>
          <button className={activity === 'search' ? 'active' : ''} onClick={() => setActivity('search')} title="Search">⌕</button>
          <button className={activity === 'git' ? 'active' : ''} onClick={() => setActivity('git')} title="Source Control">⑂</button>
          <button className={activity === 'extensions' ? 'active' : ''} onClick={() => setActivity('extensions')} title="Extensions">◫</button>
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
          {activity !== 'explorer' && <div className="planned-state">{activity === 'search' ? 'Project search' : `${activity} integration`} is planned for the next MVP stage.</div>}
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
              onChange={value => setTabs(current => current.map(tab =>
                tab.path === activeTab.path ? { ...tab, content: value ?? '', dirty: value !== tab.content } : tab
              ))}
              options={{ minimap: { enabled: true }, fontSize: 14, automaticLayout: true, wordWrap: 'off', folding: true }}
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
        <span>{project ? '⑂ main' : 'No repository'}</span>
        <span className="status-message">{status}</span>
        <span>{activeTab ? languageForFile(activeTab.name) : 'Plain Text'}</span>
        <span>UTF-8</span>
        <span>LF</span>
      </footer>
    </div>
  )
}

export default App
