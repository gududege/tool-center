package wails

import (
	"fmt"

	"github.com/gududege/tool-center/internal/application/plugin"
	domainPlugin "github.com/gududege/tool-center/internal/domain/plugin"
)

// PluginApi provides plugin-related APIs
type PluginApi struct {
	service *plugin.Service
}

// NewPluginApi creates the plugin API.
func NewPluginApi(service *plugin.Service) *PluginApi {
	return &PluginApi{service: service}
}

// GetPlugins returns the list of plugin summaries, together with the issues met while scanning
// (skipped plugins, overwritten ids) so the UI can surface them.
func (a *PluginApi) GetPlugins() (*PluginListDto, error) {
	plugins, err := a.service.List()
	if err != nil {
		return nil, fmt.Errorf("get plugins: %w", err)
	}

	dtos := make([]PluginSummaryDto, 0, len(plugins))
	for _, p := range plugins {
		dtos = append(dtos, pluginToSummary(p))
	}

	issues := a.service.LoadIssues()
	issueDtos := make([]PluginLoadIssueDto, 0, len(issues))
	for _, issue := range issues {
		issueDtos = append(issueDtos, PluginLoadIssueDto{
			Plugin:   issue.Plugin,
			Severity: string(issue.Severity),
			Reason:   issue.Reason,
		})
	}

	return &PluginListDto{Plugins: dtos, Issues: issueDtos, ScanError: a.service.LoadError()}, nil
}

// GetPlugin returns the full plugin definition
func (a *PluginApi) GetPlugin(pluginID string) (*PluginDto, error) {
	p, err := a.service.Get(pluginID)
	if err != nil {
		return nil, fmt.Errorf("get plugin %s: %w", pluginID, err)
	}

	dto := pluginToFull(p)
	return &dto, nil
}

// ReloadPlugins reloads all plugins
func (a *PluginApi) ReloadPlugins() (*ReloadPluginsResponse, error) {
	count, err := a.service.Reload()
	if err != nil {
		return nil, fmt.Errorf("reload plugins: %w", err)
	}
	return &ReloadPluginsResponse{Count: count}, nil
}

// ValidateFormData validates form data
func (a *PluginApi) ValidateFormData(pluginID string, data map[string]any) (*ValidationResultDto, error) {
	// Simple JSON Schema validation could be performed here
	return &ValidationResultDto{Valid: true}, nil
}

// ListPresets returns the named parameter snapshots stored in the plugin directory.
func (a *PluginApi) ListPresets(pluginID string) ([]PresetDto, error) {
	presets, err := a.service.ListPresets(pluginID)
	if err != nil {
		return nil, fmt.Errorf("list presets for %s: %w", pluginID, err)
	}
	dtos := make([]PresetDto, len(presets))
	for i, p := range presets {
		dtos[i] = PresetDto{Name: p.Name, FormData: p.FormData}
	}
	return dtos, nil
}

// SavePreset stores one named snapshot. The frontend sends already-masked values (passwords blank,
// binary fields removed); overwrite replaces an existing alias after the user confirms.
func (a *PluginApi) SavePreset(pluginID, name string, formData map[string]any, overwrite bool) error {
	if err := a.service.SavePreset(pluginID, name, formData, overwrite); err != nil {
		return fmt.Errorf("save preset %q for %s: %w", name, pluginID, err)
	}
	return nil
}

// DeletePreset removes one named snapshot.
func (a *PluginApi) DeletePreset(pluginID, name string) error {
	if err := a.service.DeletePreset(pluginID, name); err != nil {
		return fmt.Errorf("delete preset %q for %s: %w", name, pluginID, err)
	}
	return nil
}

func pluginToSummary(p *domainPlugin.Plugin) PluginSummaryDto {
	return PluginSummaryDto{
		ID:     p.Metadata.ID,
		Name:   p.Metadata.Name,
		NameCn: p.Metadata.NameCn,
		Navigation: NavigationDto{
			Group:   p.Navigation.Group,
			GroupCn: p.Navigation.GroupCn,
		},
	}
}

func pluginToFull(p *domainPlugin.Plugin) PluginDto {
	params := make([]ParameterMappingDto, len(p.Execution.Parameters))
	for i, pm := range p.Execution.Parameters {
		params[i] = ParameterMappingDto{
			Field:        pm.Field,
			Kind:         string(pm.Kind),
			Flag:         pm.Flag,
			Style:        pm.Style,
			Separator:    pm.Separator,
			TrueFlag:     pm.TrueFlag,
			FalseFlag:    pm.FalseFlag,
			DefaultValue: pm.DefaultValue,
		}
	}
	return PluginDto{
		Metadata: PluginMetadataDto{
			ID:            p.Metadata.ID,
			Name:          p.Metadata.Name,
			NameCn:        p.Metadata.NameCn,
			Description:   p.Metadata.Description,
			DescriptionCn: p.Metadata.DescriptionCn,
			Version:       p.Metadata.Version,
		},
		Navigation: NavigationDto{
			Group:   p.Navigation.Group,
			GroupCn: p.Navigation.GroupCn,
		},
		Form: FormDefinitionDto{
			Schema:   p.Form.Schema,
			UISchema: p.Form.UISchema,
		},
		Execution: ExecutionDefinitionDto{
			Target:           p.Execution.Target,
			Runner:           p.Execution.Runner,
			WorkingDirectory: p.Execution.WorkingDirectory,
			Parameters:       params,
		},
	}
}
