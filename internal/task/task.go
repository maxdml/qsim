package task

// Task represents a work item in the queueing system
type Task struct {
	ID                 int64   // Monotonically increased unique identifier
	ProcessingDuration int64   // Virtual time units required to process this task
	ArrivalTime        int64   // Virtual time when task arrived in the system
	EnqueueTime        int64   // Virtual time when task was dispatched to a processor's queue
	ProcessingStartTime int64  // Virtual time when processing actually started
	CompletionTime     int64   // Virtual time when processing completed
	Type               string  // Metadata indicating task type
	QueueingDelay      int64   // Number of time units task spent waiting in queue
}

// IsCompleted returns true if the task has been completed
func (t *Task) IsCompleted() bool {
	return t.CompletionTime > 0
}

// IsProcessing returns true if the task is currently being processed
func (t *Task) IsProcessing() bool {
	return t.ProcessingStartTime > 0 && !t.IsCompleted()
}

// IsQueued returns true if the task is in a queue but not yet processing
func (t *Task) IsQueued() bool {
	return t.EnqueueTime > 0 && t.ProcessingStartTime == 0
}

// WaitingTime returns the total time the task spent waiting (queueing delay)
func (t *Task) WaitingTime() int64 {
	return t.QueueingDelay
}

// ResponseTime returns the total time from arrival to completion
func (t *Task) ResponseTime() int64 {
	if t.CompletionTime == 0 {
		return 0
	}
	return t.CompletionTime - t.ArrivalTime
}

