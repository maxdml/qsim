package scheduler

import "qsim/internal/processor"

// Scheduler defines the interface for scheduling policies
type Scheduler interface {
	// SelectProcessor chooses a processor from the available idle processors
	// Returns nil if no processors are available
	SelectProcessor(processors []processor.Processor) processor.Processor
}

