package printer

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kakengloh/tsk/entity"
)

func (p *Printer) PrintMessage(m entity.Message, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(m)
	}
	route := m.Author
	if len(m.To) > 0 {
		route += " -> " + strings.Join(m.To, ", ")
	}
	if m.Resolution != nil {
		route += " (resolved by " + strings.TrimSpace(m.Resolution.Author+" "+m.Resolution.Ref) + ")"
	}
	if m.ReplyTo > 0 {
		route += fmt.Sprintf(" (reply to #%d)", m.ReplyTo)
	}
	if m.Label != "" {
		route += "  [" + m.Label + "]"
	}
	_, err := fmt.Fprintf(p.Stdout, "%s  task %d  #%d  %s  %s\n", m.CreatedAt.Local().Format("2006-01-02 15:04"), m.TaskID, m.ID, route, strings.ReplaceAll(m.Body, "\n", "\n    "))
	return err
}

func (p *Printer) PrintMessages(messages []entity.Message, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(messages)
	}
	if len(messages) == 0 {
		_, err := fmt.Fprintln(p.Stdout, "No messages.")
		return err
	}
	for _, m := range messages {
		if err := p.PrintMessage(m, false); err != nil {
			return err
		}
	}
	return nil
}

func (p *Printer) PrintThreadState(state entity.ThreadState, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(state)
	}
	if state.Status == "" {
		return nil
	}
	_, err := fmt.Fprintf(p.Stdout, "Thread  %s  r%d\n", state.Status, state.Revision)
	return err
}

func (p *Printer) PrintThread(thread entity.Thread, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(thread)
	}
	if err := p.PrintThreadState(thread.ThreadState, false); err != nil {
		return err
	}
	for _, change := range thread.StatusHistory {
		msg := ""
		if change.MessageID != 0 {
			msg = fmt.Sprintf("  #%d", change.MessageID)
		}
		if _, err := fmt.Fprintf(p.Stdout, "%s  %s  %s%s\n", change.At.Local().Format("2006-01-02 15:04"), change.Status, change.Actor, msg); err != nil {
			return err
		}
	}
	return p.PrintMessages(thread.Messages, false)
}

func (p *Printer) PrintDiscussion(result entity.DiscussionResult, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(result)
	}
	_, err := fmt.Fprintf(p.Stdout, "Thread  %s  (task revision %d)\n", result.Thread.Status, result.Revision)
	return err
}
