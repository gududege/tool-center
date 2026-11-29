package session

import "time"

// FormSession is a form session (Tab)
type FormSession struct {
	ID        string
	PluginID  string
	FormData  map[string]any
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SessionRegistry is the session registry
type SessionRegistry struct {
	Sessions map[string]*FormSession
}

// NewSessionRegistry creates a session registry
func NewSessionRegistry() *SessionRegistry {
	return &SessionRegistry{
		Sessions: make(map[string]*FormSession),
	}
}
