package entity

import "time"

type Knowledge struct {
	Key       string    `json:"key"`
	Value     string    `json:"value,omitempty"`
	Ref       string    `json:"ref,omitempty"`
	Revision  int       `json:"revision"`
	Author    string    `json:"author"`
	UpdatedAt time.Time `json:"updated_at"`
	// Only present when a snapshot omits a long value.
	ValueBytes int `json:"value_bytes,omitempty"`
}

type Resolution struct {
	Author     string    `json:"author"`
	Ref        string    `json:"ref,omitempty"`
	ResolvedAt time.Time `json:"resolved_at"`
}

type TaskContext struct {
	Verification  *Verification `json:"verification,omitempty"`
	TaskID        int           `json:"task_id"`
	Title         string        `json:"title"`
	Status        string        `json:"status"`
	Knowledge     []Knowledge   `json:"knowledge"`
	OpenQuestions []Message     `json:"open_questions"`
	NextRevision  int           `json:"next_revision"`
}
