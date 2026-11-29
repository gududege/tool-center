package wails

import "encoding/json"

// PluginListDto is the payload of GetPlugins: the plugins that loaded plus the issues met while scanning.
type PluginListDto struct {
	Plugins []PluginSummaryDto    `json:"plugins"`
	Issues  []PluginLoadIssueDto `json:"issues"`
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

// TaskDto is the task DTO
type TaskDto struct {
	ID        string `json:"id"`
	PluginID  string `json:"pluginId"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	StartedAt string `json:"startedAt,omitempty"`
	EndedAt   string `json:"endedAt,omitempty"`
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
	Theme            string            `json:"theme"`
	AccentColor      string            `json:"accentColor,omitempty"`
	FontFamily       string            `json:"fontFamily,omitempty"`
	MonoFontFamily   string            `json:"monoFontFamily,omitempty"`
	FontSize         int               `json:"fontSize,omitempty"`
	FontWeight       int               `json:"fontWeight,omitempty"`
	PluginDirectory  string            `json:"pluginDirectory"`
	Language         string            `json:"language,omitempty"`
	SidebarCollapsed bool              `json:"sidebarCollapsed"`
	SidebarSize      int               `json:"sidebarSize"`
	BottomPanelSize  int               `json:"bottomPanelSize"`
	BottomTab        string            `json:"bottomTab"`
	RunnerPaths      map[string]string `json:"runnerPaths,omitempty"`
	RunnerOptions    map[string]string `json:"runnerOptions,omitempty"`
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

// PluginHistoryEntryDto is a plugin parameter history entry
type PluginHistoryEntryDto struct {
	Timestamp string         `json:"timestamp"`
	Label     string         `json:"label"`
	FormData  map[string]any `json:"formData"`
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
