package wails

import (
	"fmt"

	"github.com/gududege/tool-center/internal/infrastructure/apppaths"
	"github.com/gududege/tool-center/internal/infrastructure/datadir"
)

// DataApi exposes data directory inspection and migration.
type DataApi struct {
	baseDir      string
	runningTasks func() (int, error)
	// prepare runs before the files are moved (closing live log handles); activate switches the
	// live log manager and runtime paths to the new data directory afterwards.
	prepare  func()
	activate func(dataDir string) error
}

// NewDataApi creates the data API. prepare runs before the migration (and before a skip) so no
// open file blocks the move; activate runs after the files are in place.
func NewDataApi(baseDir string, runningTasks func() (int, error), prepare func(), activate func(dataDir string) error) *DataApi {
	if runningTasks == nil {
		runningTasks = func() (int, error) { return 0, nil }
	}
	return &DataApi{baseDir: baseDir, runningTasks: runningTasks, prepare: prepare, activate: activate}
}

// InspectDataDirectory reports whether the old directory holds data and whether the target does.
func (a *DataApi) InspectDataDirectory(oldDir, newDir string) (*DataDirectoryStateDto, error) {
	oldAbs := apppaths.Resolve(a.baseDir, oldDir)
	newAbs := apppaths.Resolve(a.baseDir, newDir)
	state, err := datadir.Inspect(oldAbs, newAbs)
	if err != nil {
		return nil, fmt.Errorf("inspect data directory: %w", err)
	}
	return &DataDirectoryStateDto{
		Same:       state.Same,
		OldHasData: state.OldHasData,
		NewHasData: state.NewHasData,
	}, nil
}

// MigrateDataDirectory moves the managed data directories and then activates the new location.
// mode "skip" only activates.
func (a *DataApi) MigrateDataDirectory(oldDir, newDir, mode string) (*DataMigrationResultDto, error) {
	count, err := a.runningTasks()
	if err != nil {
		return nil, fmt.Errorf("cannot verify running tasks: %w", err)
	}
	if count > 0 {
		return nil, fmt.Errorf("cannot move the data directory while %d task(s) are still running; wait for them to finish", count)
	}

	parsed, err := datadir.ParseMode(mode)
	if err != nil {
		return nil, err
	}
	oldAbs := apppaths.Resolve(a.baseDir, oldDir)
	newAbs := apppaths.Resolve(a.baseDir, newDir)
	if a.prepare != nil {
		a.prepare()
	}
	result, err := datadir.Migrate(oldAbs, newAbs, parsed)
	if err != nil {
		return nil, fmt.Errorf("migrate data directory: %w", err)
	}
	if a.activate != nil {
		if err := a.activate(newAbs); err != nil {
			return nil, fmt.Errorf("activate data directory: %w", err)
		}
	}
	return &DataMigrationResultDto{
		Migrated: result.Migrated,
		Skipped:  result.Skipped,
		Deleted:  result.Deleted,
	}, nil
}
