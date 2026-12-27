package entity

import "time"

// Message is an immutable entry in a task's discussion. IDs are database-wide.
type Message struct {
	Resolution *Resolution `json:"resolution,omitempty"`
	ID         uint64      `json:"id"`
	TaskID     int         `json:"task_id"`
	Author     string      `json:"author"`
	To         []string    `json:"to,omitempty"`
	ReplyTo    uint64      `json:"reply_to,omitempty"`
	Kind       string      `json:"kind"`
	Body       string      `json:"body"`
	CreatedAt  time.Time   `json:"created_at"`
}
