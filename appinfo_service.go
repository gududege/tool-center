package main

import (
	_ "embed"
	"log"

	"github.com/gududege/tool-center/internal/adapter/wails"
	"gopkg.in/yaml.v3"
)

// build/config.yml is the wails3 build configuration; the version and repository URL
// shown on the About page both come from it as the single source of truth (wails3 uses lenient YAML parsing, so custom keys are safe).
//
//go:embed build/config.yml
var appConfigYAML []byte

// appMetaConfig declares only the fields needed by the About page; other configuration is ignored.
type appMetaConfig struct {
	Info struct {
		Version    string `yaml:"version"`
		GitHubRepo string `yaml:"githubRepo"`
	} `yaml:"info"`
}

// AppInfoService provides the application metadata needed by the About page.
type AppInfoService struct {
	version    string
	repository string
}

// NewAppInfoService builds the service by parsing the embedded config.yml.
func NewAppInfoService() *AppInfoService {
	svc := &AppInfoService{version: "unknown"}
	var cfg appMetaConfig
	if err := yaml.Unmarshal(appConfigYAML, &cfg); err != nil {
		// This should not happen in practice (the file is fixed at build time); a parse failure does not block startup.
		log.Printf("parse embedded config.yml: %v", err)
		return svc
	}
	if cfg.Info.Version != "" {
		svc.version = cfg.Info.Version
	}
	svc.repository = cfg.Info.GitHubRepo
	return svc
}

// Version returns the application version declared in build/config.yml.
// It is not exposed to the frontend: GetAppInfo carries it for the About page.
//
//wails:ignore
func (a *AppInfoService) Version() string {
	return a.version
}

// GetAppInfo returns the version and repository URL (About page).
func (a *AppInfoService) GetAppInfo() wails.AppInfoDto {
	return wails.AppInfoDto{
		Version:    a.version,
		Repository: a.repository,
	}
}
