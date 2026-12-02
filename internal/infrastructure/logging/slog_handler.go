package logging

import (
	"context"
	"log/slog"
)

// SlogHandler routes slog records into application.log (and the stdout mirror) while keeping the
// caller's key/value attributes as top-level JSON fields.
type SlogHandler struct {
	manager *Manager
	attrs   []slog.Attr
	groups  []string
}

// NewSlogHandler creates a handler writing through the manager.
func NewSlogHandler(manager *Manager) *SlogHandler {
	return &SlogHandler{manager: manager}
}

// Enabled reports whether the level passes the application.log filter.
func (h *SlogHandler) Enabled(_ context.Context, level slog.Level) bool {
	return h.manager.levelAllows(levelFromSlog(level))
}

// Handle writes one application record.
func (h *SlogHandler) Handle(_ context.Context, record slog.Record) error {
	extra := make(map[string]any)
	for _, attr := range h.attrs {
		addSlogAttr(extra, h.groups, attr)
	}
	record.Attrs(func(attr slog.Attr) bool {
		addSlogAttr(extra, h.groups, attr)
		return true
	})
	return h.manager.LogAppFields(levelFromSlog(record.Level), record.Message, extra)
}

// WithAttrs returns a handler that includes the given attributes on every record.
func (h *SlogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append(append([]slog.Attr(nil), h.attrs...), attrs...)
	return &clone
}

// WithGroup returns a handler that nests subsequent attributes below name.
func (h *SlogHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.groups = append(append([]string(nil), h.groups...), name)
	return &clone
}

func addSlogAttr(dst map[string]any, groups []string, attr slog.Attr) {
	attr.Value = attr.Value.Resolve()
	if attr.Equal(slog.Attr{}) || attr.Key == "" {
		return
	}

	target := dst
	for _, group := range groups {
		if group == "" {
			continue
		}
		next, ok := target[group].(map[string]any)
		if !ok {
			next = make(map[string]any)
			target[group] = next
		}
		target = next
	}

	if attr.Value.Kind() == slog.KindGroup {
		nested := make(map[string]any)
		for _, child := range attr.Value.Group() {
			addSlogAttr(nested, nil, child)
		}
		target[attr.Key] = nested
		return
	}
	target[attr.Key] = attr.Value.Any()
}
