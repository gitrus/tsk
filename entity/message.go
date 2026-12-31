package entity

import (
	"regexp"
	"slices"
	"strings"
	"time"
)

// Message is an immutable entry in a task's discussion. IDs are database-wide.
type Message struct {
	ID        uint64    `json:"id"`
	TaskID    int       `json:"task_id"`
	Author    string    `json:"author"`
	Mentions  []string  `json:"mentions,omitempty"`
	Label     string    `json:"label,omitempty"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	Revision  uint64    `json:"revision,omitempty"`

	// Read-only metadata from messages saved before thread resolution.
	To         []string    `json:"to,omitempty"`
	ReplyTo    uint64      `json:"reply_to,omitempty"`
	Resolution *Resolution `json:"resolution,omitempty"`
}

// Match standalone names, skipping email addresses and backtick-delimited code.
var mentionPattern = regexp.MustCompile("`[^`]*`|(?:^|[[:space:]([{,;:!?\"'])@([a-zA-Z0-9][a-zA-Z0-9_.-]*)")

func Mentions(body string) []string {
	var names []string
	for _, match := range mentionPattern.FindAllStringSubmatch(body, -1) {
		name := strings.TrimRight(match[1], ".")
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

const (
	ThreadOpen     = "open"
	ThreadResolved = "resolved"
)

type ThreadState struct {
	Status   string `json:"status,omitempty"`
	Revision uint64 `json:"revision"`
}

type ThreadChange struct {
	Status    string    `json:"status"`
	Actor     string    `json:"actor"`
	MessageID uint64    `json:"message_id,omitempty"`
	At        time.Time `json:"at"`
}

type Thread struct {
	TaskID int `json:"task_id"`
	ThreadState
	Messages      []Message      `json:"messages"`
	StatusHistory []ThreadChange `json:"status_history,omitzero"`
}

type DiscussionResult struct {
	Revision int         `json:"revision"`
	Thread   ThreadState `json:"thread"`
}
