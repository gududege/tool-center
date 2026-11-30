package wails

import "testing"

func TestRegistryApi_MigrateRefusedWhileTaskActive(t *testing.T) {
	api := NewRegistryApi(nil, func() (int, error) { return 1, nil })

	// The guard runs before the service is touched, so a nil service is fine here.
	if _, err := api.MigrateRegistryDirectory("./old", "./new", "copy"); err == nil {
		t.Fatal("expected migration to be refused while a task is running")
	}
}
