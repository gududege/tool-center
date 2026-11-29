package wails

import (
	"sync"

	"github.com/cli-tool-center/tool-center/internal/infrastructure/fonts"
)

// FontInfoDto is a system font DTO (used by the font dropdown on the settings page)
type FontInfoDto struct {
	Family    string `json:"family"`
	Monospace bool   `json:"monospace"`
}

// FontApi provides system font APIs
type FontApi struct {
	once  sync.Once
	fonts []FontInfoDto
}

// NewFontApi creates the font API
func NewFontApi() *FontApi {
	return &FontApi{}
}

// ListFonts returns fonts installed on this machine (scanned and cached on first call, sorted by family name).
func (a *FontApi) ListFonts() []FontInfoDto {
	a.once.Do(func() {
		list := fonts.ListSystemFonts()
		out := make([]FontInfoDto, 0, len(list))
		for _, f := range list {
			out = append(out, FontInfoDto{Family: f.Family, Monospace: f.Monospace})
		}
		a.fonts = out
	})
	return a.fonts
}
