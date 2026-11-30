package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
)

const registriesFileName = "registries.json"
const registriesSchemaVersion = 1

type registriesFile struct {
	SchemaVersion int                       `json:"schemaVersion"`
	Registries    []domainRegistry.Registry `json:"registries"`
}

// LoadRegistries reads <registry directory>/registries.json. A missing file is not an error: it
// just means no registry has been configured yet.
func LoadRegistries(registryDir string) ([]domainRegistry.Registry, error) {
	data, err := os.ReadFile(filepath.Join(registryDir, registriesFileName))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read registries: %w", err)
	}
	var file registriesFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse registries: %w", err)
	}
	if file.SchemaVersion != registriesSchemaVersion {
		return nil, fmt.Errorf("unsupported registries schemaVersion %d", file.SchemaVersion)
	}
	return file.Registries, nil
}

// RemoveRegistryDir deletes <registry directory>/<name> after validating the name.
func RemoveRegistryDir(registryDir, name string) error {
	if !registryNamePattern.MatchString(name) || name == "." || name == ".." {
		return fmt.Errorf("invalid registry name %q", name)
	}
	dir := filepath.Join(registryDir, name)
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat registry dir %s: %w", dir, err)
	}
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove registry dir %s: %w", dir, err)
	}
	return nil
}

// SaveRegistries writes <registry directory>/registries.json.
func SaveRegistries(registryDir string, registries []domainRegistry.Registry) error {
	if err := os.MkdirAll(registryDir, 0o755); err != nil {
		return fmt.Errorf("create registry dir: %w", err)
	}
	file := registriesFile{SchemaVersion: registriesSchemaVersion, Registries: registries}
	if file.Registries == nil {
		file.Registries = []domainRegistry.Registry{}
	}
	data, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal registries: %w", err)
	}
	data = append(data, '\n')
	target := filepath.Join(registryDir, registriesFileName)
	temp := target + ".tmp"
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		return fmt.Errorf("write registries: %w", err)
	}
	if err := os.Rename(temp, target); err != nil {
		return fmt.Errorf("commit registries: %w", err)
	}
	return nil
}
