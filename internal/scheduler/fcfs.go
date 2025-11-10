package scheduler

import (
	"math/rand"
	"qsim/internal/processor"
	"time"
)

// FCFS implements First-Come-First-Served scheduling policy
type FCFS struct {
	rng *rand.Rand
}

// NewFCFS creates a new FCFS scheduler
func NewFCFS() *FCFS {
	return &FCFS{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// SelectProcessor randomly selects an idle processor from the available processors
// Returns nil if no idle processors are available
func (f *FCFS) SelectProcessor(processors []processor.Processor) processor.Processor {
	// Collect all idle processors
	idle := make([]processor.Processor, 0)
	for _, p := range processors {
		if p.IsIdle() {
			idle = append(idle, p)
		}
	}

	if len(idle) == 0 {
		return nil
	}

	// Randomly select one of the idle processors
	return idle[f.rng.Intn(len(idle))]
}

