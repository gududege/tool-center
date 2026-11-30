package wails

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	AppVersion = "1.0.0"
	BuildTime  = "unknown"
)

// maxTextFileSize caps what ReadTextFile will load: parameter JSON files are a few KiB, and this
// keeps a mistakenly chosen large file from being read into memory and sent over the bridge.
const maxTextFileSize = 4 << 20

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

// SaveFileDialog opens a save file dialog (native system dialog). defaultName prefills the file
// name field when it is not empty.
func (a *SystemApi) SaveFileDialog(title string, filters []FileFilterDto, defaultName string) (*DialogResponse, error) {
	dialog := application.Get().Dialog.SaveFile()
	dialog.SetOptions(&application.SaveFileDialogOptions{Title: title, Filename: defaultName})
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

// ReadTextFile returns the contents of a UTF-8 text file chosen through the native open dialog.
// Used by the form's Import action, which needs the raw JSON text to validate it client-side.
func (a *SystemApi) ReadTextFile(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("read text file: empty path")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("read text file %s: %w", path, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("read text file %s: is a directory", path)
	}
	if info.Size() > maxTextFileSize {
		return "", fmt.Errorf("read text file %s: file is larger than %d bytes", path, maxTextFileSize)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read text file %s: %w", path, err)
	}
	return string(data), nil
}

// WriteTextFile writes the given text to a file chosen through the native save dialog.
// Used by the form's Export action, which writes the parameter JSON the user picked a path for.
func (a *SystemApi) WriteTextFile(path, content string) error {
	if strings.TrimSpace(path) == "" {
		return fmt.Errorf("write text file: empty path")
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("create dir for %s: %w", path, err)
		}
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("write text file %s: %w", path, err)
	}
	return nil
}
