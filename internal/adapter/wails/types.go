package wails

import "encoding/json"

// PluginListDto is the payload of GetPlugins: the plugins that loaded plus the issues met while scanning.
type PluginListDto struct {
	Plugins []PluginSummaryDto   `json:"plugins"`
	Issues  []PluginLoadIssueDto `json:"issues"`
	// ScanError is non-empty when the last scan itself failed (unreadable plugin directory), as
	// opposed to a successful scan that found no plugins. Restoring workspace tabs must not treat
	// a failed scan as "every plugin was removed".
	ScanError string `json:"scanError,omitempty"`
}

// PluginLoadIssueDto describes something that happened to one plugin during the scan.
type PluginLoadIssueDto struct {
	Plugin string `json:"plugin"`
	// Severity is "error" when the plugin was skipped, "warning" when it loaded but needs attention.
	Severity string `json:"severity"`
	Reason   string `json:"reason"`
}

// PluginSummaryDto is a plugin summary DTO, carrying only what the navigation tree renders.
type PluginSummaryDto struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	NameCn     string        `json:"name_cn,omitempty"`
	Navigation NavigationDto `json:"navigation"`
}

// PluginDto is the full plugin DTO
type PluginDto struct {
	Metadata   PluginMetadataDto      `json:"metadata"`
	Navigation NavigationDto          `json:"navigation"`
	Form       FormDefinitionDto      `json:"form"`
	Execution  ExecutionDefinitionDto `json:"execution"`
}

// PluginMetadataDto is the plugin metadata DTO
type PluginMetadataDto struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	NameCn        string `json:"name_cn,omitempty"`
	Description   string `json:"description,omitempty"`
	DescriptionCn string `json:"description_cn,omitempty"`
	Version       string `json:"version,omitempty"`
}

// NavigationDto is the navigation DTO
type NavigationDto struct {
	Group   []string `json:"group"`
	GroupCn []string `json:"group_cn,omitempty"`
}

// FormDefinitionDto is the form definition DTO
//
// Schema/UISchema pass through raw JSON bytes via json.RawMessage, preserving field definition order.
type FormDefinitionDto struct {
	Schema   json.RawMessage `json:"schema,omitempty"`
	UISchema json.RawMessage `json:"uiSchema,omitempty"`
}

// ExecutionDefinitionDto is the execution definition DTO
type ExecutionDefinitionDto struct {
	Target           string                `json:"target"`
	Runner           string                `json:"runner,omitempty"`
	WorkingDirectory string                `json:"workingDirectory,omitempty"`
	Parameters       []ParameterMappingDto `json:"parameters,omitempty"`
}

// ParameterMappingDto is the parameter mapping DTO
type ParameterMappingDto struct {
	Field        string `json:"field"`
	Kind         string `json:"kind"`
	Flag         string `json:"flag,omitempty"`
	Style        string `json:"style,omitempty"`
	Separator    string `json:"separator,omitempty"`
	TrueFlag     string `json:"trueFlag,omitempty"`
	FalseFlag    string `json:"falseFlag,omitempty"`
	DefaultValue any    `json:"defaultValue,omitempty"`
}

// RegistryPluginDto is one plugin advertised by a registry.
type RegistryPluginDto struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Description      string   `json:"description,omitempty"`
	Group            []string `json:"group,omitempty"`
	Version          string   `json:"version"`
	InstalledVersion string   `json:"installedVersion,omitempty"`
	Platforms        []string `json:"platforms"`
	// RegistryName is the configured name of the registry advertising this entry.
	RegistryName string `json:"registryName"`
}

// RegistryIssueDto is a registry or registry entry that could not be used. Code lets the UI pick a
// short localized message; Reason carries the raw detail.
type RegistryIssueDto struct {
	Registry string `json:"registry,omitempty"`
	Plugin   string `json:"plugin,omitempty"`
	Code     string `json:"code,omitempty"`
	Reason   string `json:"reason"`
}

// RegistryPluginListDto is the plugin listing returned to the UI.
type RegistryPluginListDto struct {
	Plugins []RegistryPluginDto `json:"plugins"`
	Issues  []RegistryIssueDto  `json:"issues"`
}

// PluginUpdateDto is one registry offering a version other than the installed one.
type PluginUpdateDto struct {
	RegistryName string `json:"registryName"`
	Version      string `json:"version"`
}

// InstalledPluginDto is one locally installed plugin joined with every registry offer for its id.
// Registry is empty for plugins that were not installed from a currently configured registry.
type InstalledPluginDto struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Group       []string          `json:"group,omitempty"`
	Version     string            `json:"version"`
	Registry    string            `json:"registry,omitempty"`
	Updates     []PluginUpdateDto `json:"updates"`
	InstalledAt string            `json:"installedAt,omitempty"`
}

// InstalledPluginListDto is the installed plugin listing.
type InstalledPluginListDto struct {
	Plugins []InstalledPluginDto `json:"plugins"`
}

// RegistryInstallResultDto reports whether an install wrote files, needs confirmation because the
// id is already installed, or was refused because the plugin is running.
type RegistryInstallResultDto struct {
	Status string             `json:"status"`
	Plugin *RegistryPluginDto `json:"plugin,omitempty"`
}

// RegistryDto is one configured plugin source.
type RegistryDto struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	AddedAt string `json:"addedAt,omitempty"`
}

// RegistryListDto is the configured registry listing.
type RegistryListDto struct {
	Registries []RegistryDto `json:"registries"`
}

// RegistryAddResultDto reports what adding one registry wrote.
type RegistryAddResultDto struct {
	Name    string `json:"name"`
	Plugins int    `json:"plugins"`
	Path    string `json:"path"`
}

// RegistryDirectoryStateDto reports what changing the registry directory would affect.
type RegistryDirectoryStateDto struct {
	Same       bool `json:"same"`
	OldHasData bool `json:"oldHasData"`
	NewHasData bool `json:"newHasData"`
}

// GitHubProxyProbeDto is the result of testing one GitHub mirror prefix. LatencyMs is the time to
// first byte; Error is empty when the probe succeeded.
type GitHubProxyProbeDto struct {
	Prefix    string `json:"prefix"`
	OK        bool   `json:"ok"`
	Status    int    `json:"status,omitempty"`
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}

// RegistryMigrationResultDto reports what a registry directory change did, counted in files.
type RegistryMigrationResultDto struct {
	Migrated int `json:"migrated"`
	Skipped  int `json:"skipped"`
	Deleted  int `json:"deleted"`
}

// TaskDto is the task DTO
type TaskDto struct {
	ID        string `json:"id"`
	PluginID  string `json:"pluginId"`
	Status    string `json:"status"`
	TaskType  string `json:"taskType"`
	CreatedAt string `json:"createdAt"`
	StartedAt string `json:"startedAt,omitempty"`
	EndedAt   string `json:"endedAt,omitempty"`
	ExitCode  *int   `json:"exitCode,omitempty"`
	HasOutput bool   `json:"hasOutput"`
	// HasParams reports whether the task has a sanitized parameter snapshot the rerun button can
	// use. Old rows written before this field existed have none.
	HasParams bool   `json:"hasParams"`
	Cmd       string `json:"cmd,omitempty"`
}

// TaskParamsDto is the parameter snapshot used by the rerun button.
type TaskParamsDto struct {
	TaskID          string         `json:"taskId"`
	PluginID        string         `json:"pluginId"`
	TaskType        string         `json:"taskType"`
	FormData        map[string]any `json:"formData"`
	SensitiveFields []string       `json:"sensitiveFields,omitempty"`
}

// TaskPageDto is one page of the persisted task list.
type TaskPageDto struct {
	Tasks    []TaskDto `json:"tasks"`
	Total    int       `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"pageSize"`
}

// TaskOutputDetailDto is one run's decompressed output plus its task metadata.
type TaskOutputDetailDto struct {
	RunningID       string `json:"runningId"`
	PluginID        string `json:"pluginId"`
	Cmd             string `json:"cmd,omitempty"`
	Status          string `json:"status"`
	StartedAt       string `json:"startedAt"`
	ExitCode        *int   `json:"exitCode,omitempty"`
	DurationMs      *int64 `json:"durationMs,omitempty"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutTruncated bool   `json:"stdoutTruncated"`
	StderrTruncated bool   `json:"stderrTruncated"`
	HasOutput       bool   `json:"hasOutput"`
}

// OutputEventDto is the output event DTO
type OutputEventDto struct {
	TaskID    string `json:"taskId"`
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Source    string `json:"source"`
	Message   string `json:"message"`
}

// SettingsDto is the settings DTO
type SettingsDto struct {
	Theme          string `json:"theme"`
	AccentColor    string `json:"accentColor,omitempty"`
	FontFamily     string `json:"fontFamily,omitempty"`
	MonoFontFamily string `json:"monoFontFamily,omitempty"`
	FontSize       int    `json:"fontSize,omitempty"`
	FontWeight     int    `json:"fontWeight,omitempty"`
	// DataDirectory is the root holding plugins/, registry/ and log/. An empty value means
	// "keep the stored value".
	DataDirectory string `json:"dataDirectory"`
	// Log is nil when the caller does not own it (keep the stored value).
	Log *LogSettingsDto `json:"log,omitempty"`
	// MaxOutputLines caps the output panel line count. Zero means "keep the stored value".
	MaxOutputLines   int               `json:"maxOutputLines,omitempty"`
	Language         string            `json:"language,omitempty"`
	SidebarCollapsed bool              `json:"sidebarCollapsed"`
	SidebarSize      int               `json:"sidebarSize"`
	BottomPanelSize  int               `json:"bottomPanelSize"`
	BottomTab        string            `json:"bottomTab"`
	RunnerPaths      map[string]string `json:"runnerPaths,omitempty"`
	RunnerOptions    map[string]string `json:"runnerOptions,omitempty"`
	// Proxy and RegistryProxy are nil when the caller does not own them; SaveSettings keeps the
	// stored value in that case.
	Proxy         *ProxySettingsDto         `json:"proxy,omitempty"`
	RegistryProxy *RegistryProxySettingsDto `json:"registryProxy,omitempty"`
	// OpenTabs is the workspace tab layout from the last run. It is written only by SaveOpenTabs;
	// SaveSettings always keeps the stored value.
	OpenTabs    []OpenTabDto `json:"openTabs,omitempty"`
	ActiveTabID string       `json:"activeTabId,omitempty"`
}

// LogSettingsDto is the log policy shown on Settings → Data → Log.
type LogSettingsDto struct {
	Level                string `json:"level"`
	RetentionDays        int    `json:"retentionDays"`
	CompressThresholdMiB int    `json:"compressThresholdMiB"`
	MaxInlineMiB         int    `json:"maxInlineMiB"`
}

// ProxySettingsDto is the proxy injected into plugin child processes.
type ProxySettingsDto struct {
	Mode     string `json:"mode"`
	Protocol string `json:"protocol,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// RegistryProxySettingsDto is the proxy used for registry and plugin downloads.
type RegistryProxySettingsDto struct {
	Mode           string   `json:"mode"`
	GitHubPrefixes []string `json:"githubPrefixes,omitempty"`
	Protocol       string   `json:"protocol,omitempty"`
	Host           string   `json:"host,omitempty"`
	Port           int      `json:"port,omitempty"`
	Username       string   `json:"username,omitempty"`
	Password       string   `json:"password,omitempty"`
}

// OpenTabDto is one open plugin form tab persisted in settings.json.
type OpenTabDto struct {
	ID       string         `json:"id"`
	PluginID string         `json:"pluginId"`
	Name     string         `json:"name"`
	FormData map[string]any `json:"formData,omitempty"`
	// Interactive selects the run mode of this tab; omitted/true means interactive.
	Interactive *bool `json:"interactive,omitempty"`
	// Preview shows the command preview block; omitted/true means visible.
	Preview *bool `json:"preview,omitempty"`
}

// SystemInfoDto is the system info DTO
type SystemInfoDto struct {
	AppVersion string `json:"appVersion"`
	BuildTime  string `json:"buildTime"`
	GoVersion  string `json:"goVersion"`
	Os         string `json:"os"`
}

// AppInfoDto is the About page info (from build/config.yml)
type AppInfoDto struct {
	Version    string `json:"version"`
	Repository string `json:"repository"`
}

// ApiErrorDto is the unified error DTO
type ApiErrorDto struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// RunPluginRequest is the run plugin request
type RunPluginRequest struct {
	PluginID string         `json:"pluginId"`
	FormData map[string]any `json:"formData"`
	// Cmd is the command preview the user saw, already masked by the frontend (passwords replaced,
	// binary fields omitted).
	Cmd string `json:"cmd,omitempty"`
	// TabName is the workspace tab that triggered the run.
	TabName string `json:"tabName,omitempty"`
	// Params is the sanitized parameter snapshot stored on the task for the rerun button (binary
	// fields removed, password fields blank).
	Params map[string]any `json:"params,omitempty"`
	// SensitiveFields names the password/binary fields that were removed from Params, so rerun can
	// tell the user what has to be re-entered.
	SensitiveFields []string `json:"sensitiveFields,omitempty"`
	// Interactive runs the plugin in a native terminal window instead of capturing its output.
	Interactive bool `json:"interactive,omitempty"`
}

// RunPluginResponse is the run plugin response
type RunPluginResponse struct {
	TaskID string `json:"taskId"`
}

// CancelTaskResponse is the cancel task response
type CancelTaskResponse struct {
	Success bool `json:"success"`
}

// StopTaskResponse is the force stop task response
type StopTaskResponse struct {
	Success bool `json:"success"`
}

// DeleteTaskResponse is the delete task response
type DeleteTaskResponse struct {
	Success bool `json:"success"`
}

// DeleteAllTasksResponse reports how many finished tasks were removed.
type DeleteAllTasksResponse struct {
	Deleted int `json:"deleted"`
}

// ReloadPluginsResponse is the reload plugins response
type ReloadPluginsResponse struct {
	Count int `json:"count"`
}

// ValidationResultDto is the form validation result
type ValidationResultDto struct {
	Valid  bool                 `json:"valid"`
	Errors []ValidationErrorDto `json:"errors,omitempty"`
}

// ValidationErrorDto is a validation error
type ValidationErrorDto struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// DataDirectoryStateDto reports what changing DataDirectory would affect.
type DataDirectoryStateDto struct {
	Same       bool `json:"same"`
	OldHasData bool `json:"oldHasData"`
	NewHasData bool `json:"newHasData"`
}

// DataMigrationResultDto is the outcome of moving the managed data directories.
type DataMigrationResultDto struct {
	Migrated int `json:"migrated"`
	Skipped  int `json:"skipped"`
	Deleted  int `json:"deleted"`
}

// PresetDto is one named parameter snapshot stored in a plugin directory.
type PresetDto struct {
	Name     string         `json:"name"`
	FormData map[string]any `json:"formData"`
}

// FileFilterDto is a file selection filter
type FileFilterDto struct {
	DisplayName string   `json:"displayName"`
	Patterns    []string `json:"patterns"`
}

// DialogResponse is the dialog response
type DialogResponse struct {
	Path string `json:"path,omitempty"`
}

// Event contracts
type PluginsReloadedEvent struct {
	Count int `json:"count"`
}

type TaskCreatedEvent struct {
	TaskID   string `json:"taskId"`
	PluginID string `json:"pluginId"`
	TaskType string `json:"taskType"`
}

type TaskStartedEvent struct {
	TaskID string `json:"taskId"`
}

type TaskCompletedEvent struct {
	TaskID string `json:"taskId"`
}

type TaskFailedEvent struct {
	TaskID string `json:"taskId"`
	Error  string `json:"error"`
}

type TaskCancelledEvent struct {
	TaskID string `json:"taskId"`
}

type TaskStoppedEvent struct {
	TaskID string `json:"taskId"`
}

type TaskStatusChangedEvent struct {
	TaskID    string `json:"taskId"`
	OldStatus string `json:"oldStatus"`
	NewStatus string `json:"newStatus"`
}
