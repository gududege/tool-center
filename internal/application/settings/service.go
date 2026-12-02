package settings

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gududege/tool-center/internal/domain/settings"
)

// SettingsRepository is the settings repository interface
type SettingsRepository interface {
	Get() (*settings.Settings, error)
	Save(s *settings.Settings) error
	Update(mutate func(*settings.Settings) error) error
}

// SettingsProvider returns a snapshot of the current settings. Services that depend on values the
// user can change while the app runs (directories, interpreter paths) must read through it instead
// of caching the settings they received at startup.
type SettingsProvider func() (*settings.Settings, error)

const (
	// maxOpenTabs caps what a single SaveOpenTabs call can persist. The UI never opens this many
	// tabs; the cap keeps a buggy or malicious renderer from growing settings.json without bound.
	maxOpenTabs = 200
	// tabNameMaxLength mirrors the rename limit in the frontend.
	tabNameMaxLength = 64
)

// Service is the settings application service
type Service struct {
	repo SettingsRepository
}

// NewService creates the settings service
func NewService(repo SettingsRepository) *Service {
	return &Service{
		repo: repo,
	}
}

// GetSettings returns the configuration
func (s *Service) GetSettings() (*settings.Settings, error) {
	return s.repo.Get()
}

// SaveSettings saves the configuration
func (s *Service) SaveSettings(set *settings.Settings) error {
	return s.repo.Save(set)
}

// UpdateSettings applies mutate to the stored settings under the repository lock, so a save that
// only owns some fields can never overwrite a concurrent UpdateOpenTabs/UpdateWindowSize write.
func (s *Service) UpdateSettings(mutate func(*settings.Settings) error) error {
	return s.repo.Update(mutate)
}

// UpdateOpenTabs replaces the persisted workspace tabs. This is the only writer of the OpenTabs
// field: the generic settings save keeps whatever is stored, so a settings save can never drop
// tabs that were added after the frontend loaded its copy.
func (s *Service) UpdateOpenTabs(tabs []settings.OpenTab, activeTabID string) error {
	cleaned := sanitizeOpenTabs(tabs)
	return s.repo.Update(func(cfg *settings.Settings) error {
		cfg.OpenTabs = cleaned
		cfg.ActiveTabID = activeTabID
		return nil
	})
}

// UpdateWindowSize persists only the window size, leaving every other field untouched.
func (s *Service) UpdateWindowSize(width, height int) error {
	return s.repo.Update(func(cfg *settings.Settings) error {
		cfg.WindowWidth = width
		cfg.WindowHeight = height
		return nil
	})
}

// sanitizeOpenTabs drops entries that cannot be restored and repairs empty/duplicate ids and
// names. Names are trimmed and clipped to the rename limit; empty names fall back to
// `<pluginId>_<n>`. Values beyond maxOpenTabs are ignored.
func sanitizeOpenTabs(tabs []settings.OpenTab) []settings.OpenTab {
	type candidate struct {
		pluginID    string
		id          string
		name        string
		formData    map[string]any
		interactive *bool
		preview     *bool
	}

	candidates := make([]candidate, 0, len(tabs))
	// Reserve ids supplied by usable entries first, so a generated id cannot shadow a later entry.
	reservedIDs := make(map[string]bool, len(tabs))
	for _, tab := range tabs {
		pluginID := strings.TrimSpace(tab.PluginID)
		if pluginID == "" {
			continue
		}
		name := strings.TrimSpace(tab.Name)
		if utf8.RuneCountInString(name) > tabNameMaxLength {
			name = string([]rune(name)[:tabNameMaxLength])
		}
		if id := strings.TrimSpace(tab.ID); id != "" {
			reservedIDs[id] = true
		}
		candidates = append(candidates, candidate{
			pluginID:    pluginID,
			id:          strings.TrimSpace(tab.ID),
			name:        name,
			formData:    tab.FormData,
			interactive: tab.Interactive,
			preview:     tab.Preview,
		})
	}

	cleaned := make([]settings.OpenTab, 0, len(candidates))
	usedIDs := make(map[string]bool, len(candidates))
	usedNames := make(map[string]bool, len(candidates))
	generatedID := 0

	for _, c := range candidates {
		if len(cleaned) >= maxOpenTabs {
			break
		}

		id := c.id
		if id == "" || usedIDs[id] {
			for {
				generatedID++
				candidateID := fmt.Sprintf("tab-%d", generatedID)
				if !usedIDs[candidateID] && !reservedIDs[candidateID] {
					id = candidateID
					break
				}
			}
		}
		usedIDs[id] = true

		name := c.name
		if name == "" || usedNames[strings.ToLower(name)] {
			for n := 1; ; n++ {
				candidateName := fmt.Sprintf("%s_%d", c.pluginID, n)
				if !usedNames[strings.ToLower(candidateName)] {
					name = candidateName
					break
				}
			}
		}
		usedNames[strings.ToLower(name)] = true

		interactive := true
		if c.interactive != nil {
			interactive = *c.interactive
		}
		preview := true
		if c.preview != nil {
			preview = *c.preview
		}
		cleaned = append(cleaned, settings.OpenTab{
			ID:          id,
			PluginID:    c.pluginID,
			Name:        name,
			FormData:    c.formData,
			Interactive: &interactive,
			Preview:     &preview,
		})
	}
	return cleaned
}
