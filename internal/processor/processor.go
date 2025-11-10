package processor

import "qsim/internal/task"

// Processor represents a processing unit that can execute tasks
type Processor interface {
	// ID returns the unique identifier of this processor
	ID() int64

	// QueueLength returns the number of tasks waiting in the queue
	QueueLength() int

	// CurrentTask returns the task currently being processed, or nil if idle
	CurrentTask() *task.Task

	// Enqueue adds a task to the processor's queue
	Enqueue(t *task.Task)

	// Dequeue removes and returns the next task from the queue according to the scheduling policy
	Dequeue() *task.Task

	// IsIdle returns true if the processor is not currently processing a task
	IsIdle() bool
}

// BasicProcessor is a simple implementation of the Processor interface
type BasicProcessor struct {
	id         int64
	queue      []*task.Task
	currentTask *task.Task
}

// NewBasicProcessor creates a new basic processor with the given ID
func NewBasicProcessor(id int64) *BasicProcessor {
	return &BasicProcessor{
		id:    id,
		queue: make([]*task.Task, 0),
	}
}

// ID returns the processor's unique identifier
func (p *BasicProcessor) ID() int64 {
	return p.id
}

// QueueLength returns the number of tasks in the queue
func (p *BasicProcessor) QueueLength() int {
	return len(p.queue)
}

// CurrentTask returns the task currently being processed
func (p *BasicProcessor) CurrentTask() *task.Task {
	return p.currentTask
}

// Enqueue adds a task to the end of the queue
func (p *BasicProcessor) Enqueue(t *task.Task) {
	p.queue = append(p.queue, t)
}

// Dequeue removes and returns the first task from the queue (FIFO)
func (p *BasicProcessor) Dequeue() *task.Task {
	if len(p.queue) == 0 {
		return nil
	}
	t := p.queue[0]
	p.queue = p.queue[1:]
	return t
}

// IsIdle returns true if the processor is not processing a task
func (p *BasicProcessor) IsIdle() bool {
	return p.currentTask == nil
}

// StartProcessing assigns a task to be processed by this processor
func (p *BasicProcessor) StartProcessing(t *task.Task) {
	p.currentTask = t
}

// CompleteCurrentTask marks the current task as complete and clears it
func (p *BasicProcessor) CompleteCurrentTask() *task.Task {
	completed := p.currentTask
	p.currentTask = nil
	return completed
}

