// ============================================================
// CLI Tool Center — TypeScript Types
// Matches the Go backend DTO (internal/adapter/wails/types.go)
// ============================================================

// --- Plugin ---

/** "error" means the plugin was skipped, "warning" means it loaded but needs attention. */
export type PluginLoadIssueSeverity = 'error' | 'warning'

export interface PluginLoadIssueDto {
  plugin: string
  severity: PluginLoadIssueSeverity
  reason: string
}

export interface PluginListDto {
  plugins: PluginSummaryDto[]
  issues: PluginLoadIssueDto[]
  /** Non-empty when the last scan failed (unreadable directory), as opposed to finding no plugins */
  scanError?: string
}

export interface PluginSummaryDto {
  id: string
  name: string
  name_cn?: string
  navigation: NavigationDto
}

export interface PluginDto {
  metadata: PluginMetadataDto
  navigation: NavigationDto
  form: FormDefinitionDto
  execution: ExecutionDefinitionDto
}

export interface PluginMetadataDto {
  id: string
  name: string
  name_cn?: string
  description?: string
  description_cn?: string
  version?: string
}

export interface NavigationDto {
  group: string[]
  group_cn?: string[]
}

export interface FormDefinitionDto {
  schema: any
  uiSchema?: any
}

export interface ExecutionDefinitionDto {
  target: string
  runner: string
  workingDirectory?: string
  parameters?: ParameterMappingDto[]
}

export interface ParameterMappingDto {
  field: string
  kind: string
  flag?: string
  style?: string
  separator?: string
  trueFlag?: string
  falseFlag?: string
  defaultValue?: any
}

// --- Task ---

export type TaskStatus =
  | 'created'
  | 'queued'
  | 'running'
  | 'completed'
  | 'failed'
  | 'cancelling'
  | 'cancelled'
  | 'stopping'
  | 'stopped'

export interface TaskDto {
  id: string
  pluginId: string
  status: TaskStatus
  /** "interactive" runs in a native terminal; "silent" (or missing, for old rows) is background */
  taskType?: 'interactive' | 'silent'
  createdAt: string
  startedAt?: string
  endedAt?: string
  exitCode?: number
  hasOutput?: boolean
  /** The task has a parameter snapshot the rerun button can restore */
  hasParams?: boolean
  cmd?: string
}

/** Sanitized parameter snapshot used by the rerun button */
export interface TaskParamsDto {
  taskId: string
  pluginId: string
  taskType: 'interactive' | 'silent'
  formData: Record<string, unknown>
  sensitiveFields?: string[]
}

/** One page of the persisted task list (task.log folded by runningId) */
export interface TaskPageDto {
  tasks: TaskDto[]
  total: number
  page: number
  pageSize: number
}

/** Decompressed output of one run plus its task metadata */
export interface TaskOutputDetailDto {
  runningId: string
  pluginId: string
  cmd?: string
  status: TaskStatus | 'interrupted'
  startedAt: string
  exitCode?: number
  durationMs?: number
  stdout: string
  stderr: string
  stdoutTruncated: boolean
  stderrTruncated: boolean
  hasOutput: boolean
}

/** Directories resolved at startup (and after a DataDirectory change) */
/** Whether interactive runs (native terminal) can be launched in this build/platform */
export interface TerminalSupportDto {
  available: boolean
  reason?: string
}

export interface RuntimePathsDto {
  baseDir: string
  settingsPath: string
  dataDirectory: string
  pluginsDirectory: string
  registryDirectory: string
  logDirectory: string
  writable: boolean
  startupError?: string
}

export interface DataDirectoryStateDto {
  same: boolean
  oldHasData: boolean
  newHasData: boolean
}

export type DataMigrationMode = 'copy' | 'overwrite' | 'copy-delete' | 'overwrite-delete' | 'skip'

export interface DataMigrationResultDto {
  migrated: number
  skipped: number
  deleted: number
}

// --- Output ---

export type OutputSource = 'stdout' | 'stderr' | 'system'
export type LogLevel = 'trace' | 'debug' | 'info' | 'warn' | 'error'

export interface OutputEventDto {
  taskId: string
  timestamp: string
  level: string
  source: OutputSource
  message: string
}

// --- Settings ---

/** Proxy mode for plugin processes: no proxy, the OS proxy, or an explicit proxy. */
export type ProxyMode = 'none' | 'system' | 'custom'
/** Proxy mode for registry/plugin fetching; "github" rewrites GitHub URLs through mirror prefixes. */
export type RegistryProxyMode = ProxyMode | 'github'
export type ProxyProtocol = 'http' | 'https' | 'socks5'

/** Proxy injected into plugin child processes */
export interface ProxySettingsDto {
  mode: ProxyMode
  protocol?: ProxyProtocol
  host?: string
  port?: number
  username?: string
  password?: string
}

/** Proxy used when pulling registries and downloading plugins */
export interface RegistryProxySettingsDto extends Omit<ProxySettingsDto, 'mode'> {
  mode: RegistryProxyMode
  /** Ordered GitHub mirror prefixes; each is tried in order until one succeeds */
  githubPrefixes?: string[]
}

export interface LogSettingsDto {
  level: 'debug' | 'info' | 'warn' | 'error'
  retentionDays: number
  compressThresholdMiB: number
  maxInlineMiB: number
}

export interface SettingsDto {
  theme: string
  accentColor?: string
  fontFamily?: string
  monoFontFamily?: string
  fontSize?: number
  fontWeight?: number
  /** Root holding plugins/, registry/ and log/ */
  dataDirectory: string
  log?: LogSettingsDto
  /** Output panel line cap */
  maxOutputLines?: number
  language?: string
  sidebarCollapsed: boolean
  sidebarSize: number
  bottomPanelSize: number
  bottomTab: string
  runnerPaths?: Record<string, string>
  runnerOptions?: Record<string, string>
  proxy?: ProxySettingsDto
  registryProxy?: RegistryProxySettingsDto
  /** Workspace tabs from the last run (written by SaveOpenTabs, restored on startup) */
  openTabs?: OpenTabDto[]
  activeTabId?: string
}

/** One open plugin form tab persisted in settings.json */
export interface OpenTabDto {
  id: string
  pluginId: string
  name: string
  formData?: Record<string, unknown>
  /** Run mode for this tab; omitted/true means interactive */
  interactive?: boolean
  /** Command preview visibility; omitted/true means visible */
  preview?: boolean
}

// --- Registry ---

/** One plugin advertised by a registry (installedVersion is empty when not installed) */
export interface RegistryPluginDto {
  id: string
  name: string
  description?: string
  group?: string[]
  version: string
  installedVersion?: string
  platforms: string[]
  /** Configured name of the registry advertising this entry */
  registryName: string
}

/** A registry or registry entry that could not be used */
export interface RegistryIssueDto {
  registry?: string
  plugin?: string
  /** Short machine-readable reason: outdated, duplicate_id, invalid_entry, invalid_registry */
  code?: string
  reason: string
}

/** The plugin listing a set of registries advertises */
export interface RegistryPluginListDto {
  plugins: RegistryPluginDto[]
  issues: RegistryIssueDto[]
}

/** One registry offering a version other than the installed one */
export interface PluginUpdateDto {
  registryName: string
  version: string
}

/** One locally installed plugin joined with every registry offer for its id */
export interface InstalledPluginDto {
  id: string
  name: string
  description?: string
  group?: string[]
  /** Version declared by the installed plugin.json */
  version: string
  /** Registry the plugin was installed from (empty for manually added plugins) */
  registry?: string
  updates: PluginUpdateDto[]
  installedAt?: string
}

export interface InstalledPluginListDto {
  plugins: InstalledPluginDto[]
}

/** Outcome of an install: installed, conflict (needs overwrite confirmation) or busy (task running) */
export type RegistryInstallStatus = 'installed' | 'conflict' | 'busy'

export interface RegistryInstallResultDto {
  status: RegistryInstallStatus
  plugin?: RegistryPluginDto
}

/** One configured plugin source: a name plus an aggregate registry.json address */
export interface RegistryDto {
  name: string
  address: string
  addedAt?: string
}

export interface RegistryListDto {
  registries: RegistryDto[]
}

export interface RegistryAddResultDto {
  name: string
  plugins: number
  path: string
}

/**
 * How to handle the old registry data when the registry directory changes.
 * copy/migrate variants: copy-skip keeps files already in the new directory, copy-overwrite
 * replaces them; the *-delete variants remove the old directory entirely afterwards.
 */
export type RegistryMigrationMode =
  | 'delete'
  | 'copy'
  | 'copy-delete'
  | 'copy-skip'
  | 'copy-overwrite'
  | 'copy-overwrite-delete'

/** What changing the registry directory would affect */
export interface RegistryDirectoryStateDto {
  same: boolean
  oldHasData: boolean
  newHasData: boolean
}

/** What a registry directory change did, counted in files */
export interface RegistryMigrationResultDto {
  migrated: number
  skipped: number
  deleted: number
}

/** Result of a connectivity test for one GitHub mirror prefix */
export interface GitHubProxyProbeDto {
  /** Normalized prefix that was tested (trailing slash included) */
  prefix: string
  ok: boolean
  status?: number
  /** Time to first byte in milliseconds */
  latencyMs: number
  error?: string
}

// --- System ---

export interface SystemInfoDto {
  appVersion: string
  buildTime: string
  goVersion: string
  os: string
}

export interface AppInfoDto {
  version: string
  repository: string
}

/** Installed system fonts (font dropdown on the settings page) */
export interface FontInfoDto {
  family: string
  monospace: boolean
}

// --- API Request/Response ---

export interface RunPluginRequest {
  pluginId: string
  formData: Record<string, unknown>
  /** Command preview the user saw, with passwords masked and binary values omitted */
  cmd?: string
  tabName?: string
  /** Sanitized parameter snapshot stored with the task (binary removed, passwords blank) */
  params?: Record<string, unknown>
  /** Password/binary fields removed from params, shown to the user on rerun */
  sensitiveFields?: string[]
  /** Run in a native terminal window instead of capturing output */
  interactive?: boolean
}

export interface RunPluginResponse {
  taskId: string
}

export interface CancelTaskResponse {
  success: boolean
}

export interface StopTaskResponse {
  success: boolean
}

export interface DeleteTaskResponse {
  success: boolean
}

export interface DeleteAllTasksResponse {
  deleted: number
}

export interface ReloadPluginsResponse {
  count: number
}

export interface ValidationResultDto {
  valid: boolean
  errors?: ValidationErrorDto[]
}

export interface ValidationErrorDto {
  path: string
  message: string
}

export interface PresetDto {
  name: string
  formData: Record<string, unknown>
}

export interface ApiErrorDto {
  code: string
  message: string
  details?: string
}

export interface FileFilterDto {
  displayName: string
  patterns: string[]
}

export interface DialogResponse {
  path?: string
}

// --- Event Payloads ---

export interface PluginsReloadedEvent {
  count: number
}

export interface TaskCreatedEvent {
  taskId: string
  pluginId: string
  taskType?: 'interactive' | 'silent'
}

export interface TaskStartedEvent {
  taskId: string
}

export interface TaskCompletedEvent {
  taskId: string
}

export interface TaskFailedEvent {
  taskId: string
  error: string
}

export interface TaskCancelledEvent {
  taskId: string
}

export interface TaskStoppedEvent {
  taskId: string
}

export interface TaskStatusChangedEvent {
  taskId: string
  oldStatus: TaskStatus
  newStatus: TaskStatus
}

// --- UI types ---

export interface MenuNode {
  id: string
  name: string
  children: MenuNode[]
  pluginId?: string
}

export interface Tab {
  id: string
  pluginId: string
  /** Unique, user-visible tab name (defaults to `<pluginId>_<n>`, renameable) */
  name: string
  /** Raw RJSF form data for this tab; owned by tabStore and persisted in settings.json */
  formData: Record<string, unknown>
  /** Run mode: true opens a native terminal, false runs silently. Persisted per tab. */
  interactive: boolean
  /** Command preview visibility, on by default. Persisted per tab. */
  preview: boolean
  /** Runtime-only: the last task started from this tab (not persisted) */
  taskId?: string
}

export interface OutputLine {
  timestamp: string
  source: OutputSource
  level: string
  message: string
}

export type PanelPosition = 'bottom' | 'right' | 'hidden'
