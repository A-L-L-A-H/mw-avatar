package store

import (
	"errors"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

const maxStoredObservations = 2000

// ErrSetupAlreadyCompleted is returned when attempting to run initial superuser setup twice.
var ErrSetupAlreadyCompleted = errors.New("initial RADAR superuser setup is already completed")

// DefaultEnvMonitorConfig returns the standard real-signals-only monitoring config.
func DefaultEnvMonitorConfig(now time.Time) model.EnvMonitorConfig {
	return model.EnvMonitorConfig{
		Enabled:                true,
		AutoEnabledAt:          now.UTC(),
		IncludeHostInterfaces:  true,
		IncludeRuntimeMetrics:  true,
		IncludeCollectorHealth: true,
		IncludeStorageHealth:   true,
	}
}