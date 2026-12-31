package entity

import "time"

type Knowledge struct {
	Key       string    `json:"key"`
	Value     string    `json:"value,omitempty"`
	Ref       string    `json:"ref,omitempty"`
	Revision  int       `json:"revision"`
	Author    string    `json:"author"`
	UpdatedAt time.Time `json:"updated_at"`
	Removed   bool      `json:"removed,omitempty"`
	// Only present when a snapshot omits a long value.
	ValueBytes int `json:"value_bytes,omitempty"`
}

type Resolution struct {
	Author     string    `json:"author"`
	Ref        string    `json:"ref,omitempty"`
	ResolvedAt time.Time `json:"resolved_at"`
}

type TaskContext struct {
	TaskID       int         `json:"task_id"`
	Title        string      `json:"title"`
	Status       string      `json:"status"`
	Knowledge    []Knowledge `json:"knowledge"`
	Thread       ThreadState `json:"thread"`
	NextRevision int         `json:"next_revision"`
}

type TaskDetails struct {
	Task         Task
	Revision     int
	Fields       []Knowledge
	Thread       ThreadState
	MessageCount int
}
