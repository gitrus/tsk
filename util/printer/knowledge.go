package printer

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kakengloh/tsk/entity"
)

func (p *Printer) PrintKnowledgeEntry(item entity.Knowledge, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(item)
	}
	value := item.Value
	if item.Removed {
		value = "[removed]"
	}
	if item.ValueBytes > 0 {
		value = fmt.Sprintf("[%d bytes omitted]", item.ValueBytes)
	}
	if item.Ref != "" {
		value += "  ref=" + item.Ref
	}
	_, err := fmt.Fprintf(p.Stdout, "%s  r%d  %s  %s\n", item.Key, item.Revision, item.Author, value)
	return err
}

func (p *Printer) PrintKnowledge(items []entity.Knowledge, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(items)
	}
	for _, item := range items {
		if err := p.PrintKnowledgeEntry(item, false); err != nil {
			return err
		}
	}
	return nil
}

func (p *Printer) PrintContext(s entity.TaskContext, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(s)
	}
	if _, err := fmt.Fprintf(p.Stdout, "Task %d  %s  [%s]  snapshot %d\n", s.TaskID, s.Title, s.Status, s.NextRevision); err != nil {
		return err
	}
	if err := p.PrintKnowledge(s.Knowledge, false); err != nil {
		return err
	}
	for _, item := range s.Knowledge {
		if item.ValueBytes > 0 {
			if _, err := fmt.Fprintf(p.Stdout, "Read full value: tsk know ls %d %s\n", s.TaskID, item.Key); err != nil {
				return err
			}
		}
	}
	return p.PrintThreadState(s.Thread, false)
}

func (p *Printer) PrintDetails(s entity.TaskDetails, asJSON bool) error {
	t := s.Task
	if asJSON {
		row := taskJSON(t)
		row["revision"] = s.Revision
		row["fields"] = s.Fields
		row["thread"] = s.Thread
		row["message_count"] = s.MessageCount
		return json.NewEncoder(p.Stdout).Encode(row)
	}

	var out strings.Builder
	fmt.Fprintf(&out, "#%d  %s\nStatus    %s\nPriority  %s\n", t.ID, t.Title, t.Status, t.Priority)
	if !t.Due.IsZero() {
		fmt.Fprintf(&out, "Due       %s\n", t.Due.Format("2006-01-02 15:04"))
	}
	fmt.Fprintf(&out, "Revision  %d\n", s.Revision)
	if len(t.Notes) > 0 {
		out.WriteString("\nNotes\n")
		for _, note := range t.Notes {
			fmt.Fprintf(&out, "  %s\n", note)
		}
	}
	if len(s.Fields) > 0 {
		out.WriteString("\nFields\n")
		for _, field := range s.Fields {
			fmt.Fprintf(&out, "  %s  %s", field.Key, field.Value)
			if field.Ref != "" {
				fmt.Fprintf(&out, "  ref=%s", field.Ref)
			}
			out.WriteByte('\n')
		}
	}
	if s.MessageCount > 0 {
		label := "messages"
		if s.MessageCount == 1 {
			label = "message"
		}
		fmt.Fprintf(&out, "\nDiscussion  %s  (%d %s)\n", s.Thread.Status, s.MessageCount, label)
	}
	_, err := fmt.Fprint(p.Stdout, out.String())
	return err
}
