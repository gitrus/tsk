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
	_, err := fmt.Fprintf(p.Stdout, "%s  task %d  #%d  %s  [%s] %s\n", m.CreatedAt.Local().Format("2006-01-02 15:04"), m.TaskID, m.ID, route, m.Kind, strings.ReplaceAll(m.Body, "\n", "\n    "))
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
