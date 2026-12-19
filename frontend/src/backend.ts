// Single backend facade for both shells:
//   - desktop: Wails Go bindings
//   - Android: window.akariAndroid JavaScript bridge provided by MainActivity
import * as Desktop from '../wailsjs/go/main/App'
import { EventsOn as DesktopEventsOn } from '../wailsjs/runtime/runtime'

export type FileEntry = {
  name: string
  path: string
  isDir: boolean
  size: number
}

export type LanguageRecord = {
  id: string
  name: string
  extensions: string[]
  filenames: string[]
  monaco: string
  toolchains: string[]
  build: string
  run: string
  note: string
  engine: string
}

export type Diagnostic = {
  path: string
  line: number
  column: number
  severity: string
  message: string
}

export type BuildResult = {
  language: string
  command: string
  exitCode: number
  output: string
  diagnostics: Diagnostic[]
  durationMs: number
}

export type GitFile = { path: string, status: string }
export type GitState = { root: string, branch: string, files: GitFile[] }
export type SearchMatch = { path: string, line: number, content: string }
export type Extension = { id: string, name: string, version: string, description: string, enabled: boolean }
export type Settings = {
  theme: 'dark' | 'light'
  fontSize: number
  wordWrap: boolean
  minimap: boolean
  autoSave: boolean
  extensions: Record<string, boolean>
}

type AndroidBridge = {
  call: (method: string, argsJson: string) => string
}

declare global {
  interface Window {
    akariAndroid?: AndroidBridge
    __akariResolve?: (id: string, payload: string) => void
    __akariEvent?: (name: string, payload: string) => void
  }
}

function isAndroid(): boolean {
  return typeof window !== 'undefined' && !!window.akariAndroid
}

type PendingCall = {
  resolve: (value: unknown) => void
  reject: (reason: Error) => void
}

const pendingCalls = new Map<string, PendingCall>()
const localListeners = new Map<string, Set<(data: unknown) => void>>()

if (typeof window !== 'undefined') {
  window.__akariResolve = (id: string, payload: string) => {
    const pending = pendingCalls.get(id)
    if (!pending) return
    pendingCalls.delete(id)
    try {
      const parsed = JSON.parse(payload) as { ok?: boolean, value?: unknown, error?: string }
      if (parsed.ok) pending.resolve(parsed.value)
      else pending.reject(new Error(parsed.error || 'Android bridge error'))
    } catch (err) {
      pending.reject(new Error(String(err)))
    }
  }

  window.__akariEvent = (name: string, payload: string) => {
    let data: unknown = payload
    try {
      data = JSON.parse(payload)
    } catch {
      // Plain text payloads (for example terminal output) stay strings.
    }
    const listeners = localListeners.get(name)
    if (listeners) listeners.forEach(listener => listener(data))
  }
}

const desktopCalls: Record<string, Function> = {
  OpenProject: Desktop.OpenProject,
  ListDir: Desktop.ListDir,
  ReadFile: Desktop.ReadFile,
  WriteFile: Desktop.WriteFile,
  CreateFile: Desktop.CreateFile,
  CreateDirectory: Desktop.CreateDirectory,
  StartTerminal: Desktop.StartTerminal,
  TerminalWrite: Desktop.TerminalWrite,
  StopTerminal: Desktop.StopTerminal,
  RunCommand: Desktop.RunCommand,
  StopRun: Desktop.StopRun,
  DetectProject: Desktop.DetectProject,
  SearchFiles: Desktop.SearchFiles,
  GetGitStatus: Desktop.GetGitStatus,
  GetGitDiff: Desktop.GetGitDiff,
  StageGitFiles: Desktop.StageGitFiles,
  CommitGitChanges: Desktop.CommitGitChanges,
  GetSettings: Desktop.GetSettings,
  SaveSettings: Desktop.SaveSettings,
  ListExtensions: Desktop.ListExtensions,
  ChooseExtensionFolder: Desktop.ChooseExtensionFolder,
  InstallExtension: Desktop.InstallExtension,
  SetExtensionEnabled: Desktop.SetExtensionEnabled,
  RemoveExtension: Desktop.RemoveExtension,
  BuildFile: Desktop.BuildFile,
  GetToolchains: Desktop.GetToolchains,
  ListLanguages: Desktop.ListLanguages,
}

async function call<T>(method: string, ...args: unknown[]): Promise<T> {
  if (isAndroid()) {
    const raw = window.akariAndroid!.call(method, JSON.stringify(args))
    let parsed: { ok?: boolean, value?: unknown, error?: string, pending?: string }
    try {
      parsed = JSON.parse(raw)
    } catch (err) {
      throw new Error(`Android bridge returned invalid JSON: ${String(err)}`)
    }
    if (parsed.pending) {
      return new Promise<T>((resolve, reject) => {
        pendingCalls.set(parsed.pending!, {
          resolve: resolve as (value: unknown) => void,
          reject,
        })
      })
    }
    if (!parsed.ok) throw new Error(parsed.error || 'Android bridge error')
    return parsed.value as T
  }

  const implementation = desktopCalls[method] as ((...args: unknown[]) => Promise<unknown>) | undefined
  if (!implementation) throw new Error(`Unknown backend method: ${method}`)
  return await implementation(...args) as T
}

export function eventsOn<T = unknown>(name: string, callback: (data: T) => void): () => void {
  if (isAndroid()) {
    let listeners = localListeners.get(name)
    if (!listeners) {
      listeners = new Set()
      localListeners.set(name, listeners)
    }
    const wrapped = callback as (data: unknown) => void
    listeners.add(wrapped)
    return () => { listeners?.delete(wrapped) }
  }
  return DesktopEventsOn(name, callback as (data: any) => void)
}

export const OpenProject = () => call<string>('OpenProject')
export const ListDir = (path: string) => call<FileEntry[]>('ListDir', path)
export const ReadFile = (path: string) => call<string>('ReadFile', path)
export const WriteFile = (path: string, content: string) => call<void>('WriteFile', path, content)
export const CreateFile = (parent: string, name: string) => call<string>('CreateFile', parent, name)
export const CreateDirectory = (parent: string, name: string) => call<string>('CreateDirectory', parent, name)
export const StartTerminal = (cwd: string) => call<void>('StartTerminal', cwd)
export const TerminalWrite = (data: string) => call<void>('TerminalWrite', data)
export const StopTerminal = () => call<void>('StopTerminal')
export const RunCommand = (command: string, cwd: string) => call<void>('RunCommand', command, cwd)
export const StopRun = () => call<void>('StopRun')
export const DetectProject = (cwd: string) => call<string>('DetectProject', cwd)
export const SearchFiles = (query: string) => call<SearchMatch[]>('SearchFiles', query)
export const GetGitStatus = () => call<GitState>('GetGitStatus')
export const GetGitDiff = (path: string, staged: boolean) => call<string>('GetGitDiff', path, staged)
export const StageGitFiles = (paths: string[]) => call<void>('StageGitFiles', paths)
export const CommitGitChanges = (message: string) => call<void>('CommitGitChanges', message)
export const GetSettings = () => call<Settings>('GetSettings')
export const SaveSettings = (settings: Settings) => call<void>('SaveSettings', settings)
export const ListExtensions = () => call<Extension[]>('ListExtensions')
export const ChooseExtensionFolder = () => call<string>('ChooseExtensionFolder')
export const InstallExtension = (path: string) => call<void>('InstallExtension', path)
export const SetExtensionEnabled = (id: string, enabled: boolean) => call<void>('SetExtensionEnabled', id, enabled)
export const RemoveExtension = (id: string) => call<void>('RemoveExtension', id)
export const BuildFile = (path: string, languageID: string, mode: string) => call<BuildResult>('BuildFile', path, languageID, mode)
export const GetToolchains = () => call<Record<string, string>>('GetToolchains')
export const ListLanguages = () => call<LanguageRecord[]>('ListLanguages')
