package printer

import (
	"encoding/json"
	"fmt"

	"github.com/kakengloh/tsk/entity"
)

func (p *Printer) PrintKnowledgeEntry(item entity.Knowledge, asJSON bool) error {
	if asJSON {
		return json.NewEncoder(p.Stdout).Encode(item)
	}
	value := item.Value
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
	if s.Verification != nil {
		if err := p.PrintVerification(*s.Verification, false); err != nil {
			return err
		}
	}
	if err := p.PrintKnowledge(s.Knowledge, false); err != nil {
		return err
	}
	for _, item := range s.Knowledge {
		if item.ValueBytes > 0 {
			if _, err := fmt.Fprintf(p.Stdout, "Read full value: tsk know ls %d --key %s\n", s.TaskID, item.Key); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(p.Stdout, "Open questions: %d\n", len(s.OpenQuestions)); err != nil {
		return err
	}
	for _, m := range s.OpenQuestions {
		if err := p.PrintMessage(m, false); err != nil {
			return err
		}
	}
	return nil
}
