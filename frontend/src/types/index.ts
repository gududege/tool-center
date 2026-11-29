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
  createdAt: string
  startedAt?: string
  endedAt?: string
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

export interface SettingsDto {
  theme: string
  accentColor?: string
  fontFamily?: string
  monoFontFamily?: string
  fontSize?: number
  fontWeight?: number
  pluginDirectory: string
  language?: string
  sidebarCollapsed: boolean
  sidebarSize: number
  bottomPanelSize: number
  bottomTab: string
  runnerPaths?: Record<string, string>
  runnerOptions?: Record<string, string>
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

export interface PluginHistoryEntryDto {
  timestamp: string
  label: string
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
  title: string
  dirty: boolean
  taskId?: string
}

export interface OutputLine {
  timestamp: string
  source: OutputSource
  level: string
  message: string
}

export type PanelPosition = 'bottom' | 'right' | 'hidden'
