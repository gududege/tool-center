package wails

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	AppVersion = "1.0.0"
	BuildTime  = "unknown"
)

// SystemApi provides system-related APIs
type SystemApi struct{}

// NewSystemApi creates the system API
func NewSystemApi() *SystemApi {
	return &SystemApi{}
}

// GetSystemInfo returns system information
func (a *SystemApi) GetSystemInfo() SystemInfoDto {
	return SystemInfoDto{
		AppVersion: AppVersion,
		BuildTime:  BuildTime,
		GoVersion:  runtime.Version(),
		Os:         runtime.GOOS,
	}
}

// applyOpenFilters adds the DTO's []FileFilterDto to the open file dialog builder.
// Wails' FileFilter.Pattern is a single semicolon-separated string (e.g. "*.txt;*.csv"), while the DTO uses an array.
func applyOpenFilters(dialog *application.OpenFileDialogStruct, filters []FileFilterDto) *application.OpenFileDialogStruct {
	for _, f := range filters {
		dialog = dialog.AddFilter(f.DisplayName, strings.Join(f.Patterns, ";"))
	}
	return dialog
}

// applySaveFilters adds the DTO's []FileFilterDto to the save file dialog builder.
func applySaveFilters(dialog *application.SaveFileDialogStruct, filters []FileFilterDto) *application.SaveFileDialogStruct {
	for _, f := range filters {
		dialog = dialog.AddFilter(f.DisplayName, strings.Join(f.Patterns, ";"))
	}
	return dialog
}

// OpenFileDialog opens a file selection dialog (native system dialog).
// When cancelled it returns an empty DialogResponse (path is an empty string), which the frontend handles.
func (a *SystemApi) OpenFileDialog(title string, filters []FileFilterDto) (*DialogResponse, error) {
	dialog := application.Get().Dialog.OpenFile()
	dialog.SetTitle(title)
	dialog = applyOpenFilters(dialog, filters)
	path, err := dialog.CanChooseFiles(true).CanChooseDirectories(false).PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	return &DialogResponse{Path: path}, nil
}

// OpenFolderDialog opens a folder selection dialog (native system dialog).
func (a *SystemApi) OpenFolderDialog(title string) (*DialogResponse, error) {
	dialog := application.Get().Dialog.OpenFile()
	dialog.SetTitle(title)
	path, err := dialog.CanChooseFiles(false).CanChooseDirectories(true).PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	return &DialogResponse{Path: path}, nil
}

// SaveFileDialog opens a save file dialog (native system dialog).
func (a *SystemApi) SaveFileDialog(title string, filters []FileFilterDto) (*DialogResponse, error) {
	dialog := application.Get().Dialog.SaveFile()
	dialog.SetOptions(&application.SaveFileDialogOptions{Title: title})
	dialog = applySaveFilters(dialog, filters)
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	return &DialogResponse{Path: path}, nil
}

// OpenURL opens a link in the system default browser (the GitHub address on the About page).
// Only http/https is accepted, to avoid being invoked as an arbitrary protocol handler.
func (a *SystemApi) OpenURL(url string) error {
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return fmt.Errorf("unsupported url scheme: %s", url)
	}
	return application.Get().Browser.OpenURL(url)
}
