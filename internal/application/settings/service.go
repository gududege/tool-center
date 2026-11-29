package settings

import (
	"github.com/cli-tool-center/tool-center/internal/domain/settings"
)

// SettingsRepository is the settings repository interface
type SettingsRepository interface {
	Get() (*settings.Settings, error)
	Save(s *settings.Settings) error
}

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
