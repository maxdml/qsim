package simulator

import (
	"qsim/internal/config"
	"qsim/internal/processor"
	"qsim/internal/scheduler"
	"qsim/internal/task"
)

// Simulator runs the queueing theory simulation
type Simulator struct {
	config      *config.Config
	processors  []processor.Processor
	scheduler   scheduler.Scheduler
	tasks       []*task.Task
	pendingTasks []*task.Task // Tasks that have arrived but not yet assigned to a processor
	currentTime int64
	nextTaskID  int64
	nextArrivalTime int64
	shutdown    chan struct{} // Channel to signal shutdown
}

// NewSimulator creates a new simulator with the given configuration
func NewSimulator(cfg *config.Config, sched scheduler.Scheduler) *Simulator {
	// Create processors
	procs := make([]processor.Processor, cfg.NumProcessors)
	for i := 0; i < cfg.NumProcessors; i++ {
		procs[i] = processor.NewBasicProcessor(int64(i + 1))
	}

	// Generate first arrival time
	firstArrival := cfg.ArrivalDistribution.Next()

	sim := &Simulator{
		config:          cfg,
		processors:      procs,
		scheduler:       sched,
		tasks:           make([]*task.Task, 0),
		pendingTasks:    make([]*task.Task, 0),
		currentTime:     0,
		nextTaskID:      1,
		nextArrivalTime: firstArrival,
		shutdown:        make(chan struct{}, 1), // Buffered to prevent blocking
	}

	return sim
}

// Run executes the simulation until termination conditions are met
func (s *Simulator) Run() {
	stepCount := 0
	for s.shouldContinue() {
		s.step()
		stepCount++
		// Check shutdown more frequently for very fast simulations
		// (every 1000 steps as a safety check, though shouldContinue already checks)
		if stepCount%1000 == 0 {
			select {
			case <-s.shutdown:
				return
			default:
			}
		}
	}
}

// step performs one iteration of the simulation (advances time by 1 unit)
func (s *Simulator) step() {
	s.currentTime++

	// 1. Update progress of currently processing tasks and check for completions
	s.updateProcessingTasks()

	// 2. Check if it's time for a new task to arrive
	s.checkNewArrivals()

	// 3. Assign pending tasks to free processors
	s.assignTasksToProcessors()

	// 4. Update queueing delay for tasks that cannot be dispatched
	s.updateQueueingDelay()
}

// shouldContinue determines if the simulation should continue
func (s *Simulator) shouldContinue() bool {
	// Check for shutdown signal (non-blocking)
	select {
	case <-s.shutdown:
		return false
	default:
	}

	// Stop if we've reached max time
	if s.config.MaxTime > 0 && s.currentTime >= s.config.MaxTime {
		return false
	}

	// Stop if we've reached max tasks and all tasks are completed
	if s.config.MaxTasks > 0 {
		completedCount := int64(0)
		for _, t := range s.tasks {
			if t.IsCompleted() {
				completedCount++
			}
		}
		if completedCount >= s.config.MaxTasks {
			// Check if there are any tasks still processing or pending
			hasActiveTasks := false
			for _, p := range s.processors {
				if !p.IsIdle() {
					hasActiveTasks = true
					break
				}
			}
			if !hasActiveTasks && len(s.pendingTasks) == 0 {
				return false
			}
		}
	}

	// Continue if there are tasks still processing, pending, or queued
	hasActiveTasks := false
	for _, p := range s.processors {
		if !p.IsIdle() || p.QueueLength() > 0 {
			hasActiveTasks = true
			break
		}
	}
	if hasActiveTasks || len(s.pendingTasks) > 0 {
		return true
	}

	// Continue if we haven't reached next arrival time yet (for open loop)
	if s.config.OpenLoop && s.currentTime < s.nextArrivalTime {
		return true
	}

	// Otherwise stop
	return false
}

// updateProcessingTasks updates tasks currently being processed and marks completed ones
func (s *Simulator) updateProcessingTasks() {
	for _, p := range s.processors {
		if !p.IsIdle() {
			currTask := p.CurrentTask()
			if currTask != nil {
				// Check if task is complete
				elapsed := s.currentTime - currTask.ProcessingStartTime
				if elapsed >= currTask.ProcessingDuration {
					// Task is complete
					currTask.CompletionTime = s.currentTime
					completed := p.(*processor.BasicProcessor).CompleteCurrentTask()
					if completed != nil {
						// Handle closed loop: if not open loop, task might return to system
						// For now, we just mark it complete
					}
				}
			}
		}
	}
}

// checkNewArrivals checks if a new task should arrive and creates it if needed
func (s *Simulator) checkNewArrivals() {
	if s.currentTime >= s.nextArrivalTime {
		// Create new task
		newTask := &task.Task{
			ID:                 s.nextTaskID,
			ProcessingDuration: s.config.ProcessingDistribution.Next(),
			ArrivalTime:        s.currentTime,
			Type:               "default",
		}
		s.nextTaskID++

		// Add to pending tasks
		s.pendingTasks = append(s.pendingTasks, newTask)
		s.tasks = append(s.tasks, newTask)

		// Generate next arrival time
		if s.config.OpenLoop {
			interArrivalTime := s.config.ArrivalDistribution.Next()
			s.nextArrivalTime = s.currentTime + interArrivalTime
		} else {
			// Closed loop: next arrival happens after current task completes
			// This will be handled differently - for now, we'll use the same logic
			interArrivalTime := s.config.ArrivalDistribution.Next()
			s.nextArrivalTime = s.currentTime + interArrivalTime
		}
	}
}

// assignTasksToProcessors assigns pending tasks to free processors
func (s *Simulator) assignTasksToProcessors() {
	// Process pending tasks in order (FCFS)
	remainingPending := make([]*task.Task, 0)

	for _, t := range s.pendingTasks {
		// Try to find a free processor
		selectedProc := s.scheduler.SelectProcessor(s.processors)
		if selectedProc != nil {
			// Assign task to processor
			t.EnqueueTime = s.currentTime
			basicProc := selectedProc.(*processor.BasicProcessor)
			basicProc.Enqueue(t)
			
			// If processor is idle, start processing immediately
			if basicProc.IsIdle() {
				nextTask := basicProc.Dequeue()
				if nextTask != nil {
					nextTask.ProcessingStartTime = s.currentTime
					// Calculate queueing delay as time from enqueue to processing start
					if nextTask.EnqueueTime > 0 {
						nextTask.QueueingDelay = s.currentTime - nextTask.EnqueueTime
					}
					basicProc.StartProcessing(nextTask)
				}
			}
		} else {
			// No free processor, keep in pending
			remainingPending = append(remainingPending, t)
		}
	}

	s.pendingTasks = remainingPending

	// Also check processors with queued tasks - if they become idle, start next task
	for _, p := range s.processors {
		basicProc := p.(*processor.BasicProcessor)
		if basicProc.IsIdle() && basicProc.QueueLength() > 0 {
			nextTask := basicProc.Dequeue()
			if nextTask != nil {
				nextTask.ProcessingStartTime = s.currentTime
				// Calculate queueing delay as time from enqueue to processing start
				if nextTask.EnqueueTime > 0 {
					nextTask.QueueingDelay = s.currentTime - nextTask.EnqueueTime
				}
				basicProc.StartProcessing(nextTask)
			}
		}
	}
}

// updateQueueingDelay increments the queueing delay for tasks that are waiting
func (s *Simulator) updateQueueingDelay() {
	// Update delay for pending tasks (not yet assigned to any processor)
	// These tasks haven't been enqueued yet, so we increment their delay
	for _, t := range s.pendingTasks {
		if t.EnqueueTime == 0 {
			t.QueueingDelay++
		}
	}

	// For tasks in processor queues, the queueing delay will be calculated
	// when they start processing (as ProcessingStartTime - EnqueueTime)
	// So we don't need to increment it here
}

// GetTasks returns all tasks that have been created during the simulation
func (s *Simulator) GetTasks() []*task.Task {
	return s.tasks
}

// GetCurrentTime returns the current simulation time
func (s *Simulator) GetCurrentTime() int64 {
	return s.currentTime
}

// Shutdown signals the simulator to stop gracefully
func (s *Simulator) Shutdown() {
	select {
	case s.shutdown <- struct{}{}:
	default:
		// Already shutting down
	}
}

