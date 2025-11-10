package config

import "qsim/internal/distribution"

// Config holds all simulation parameters
type Config struct {
	NumProcessors        int
	ArrivalDistribution  distribution.Distribution
	ProcessingDistribution distribution.Distribution
	MaxTime              int64  // Maximum simulation time (0 = unlimited)
	MaxTasks             int64  // Maximum number of tasks to process (0 = unlimited)
	OpenLoop             bool   // true for open loop, false for closed loop
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		NumProcessors:         1,
		ArrivalDistribution:   distribution.NewUniform(1, 1), // Default: uniform arrival every 1 time unit
		ProcessingDistribution: distribution.NewUniform(100, 100), // Default: uniform 100 units
		MaxTime:               0, // No time limit by default
		MaxTasks:              0, // No task limit by default
		OpenLoop:              true, // Default to open loop
	}
}

