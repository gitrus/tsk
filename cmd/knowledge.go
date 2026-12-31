package cmd

import (
	"errors"
	"regexp"

	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
	"github.com/kakengloh/tsk/util/printer"
)

var knowledgeKey = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_./-]*$")

func newFieldCommand(store repository.KnowledgeRepository, legacy bool) *cobra.Command {
	c := &cobra.Command{Use: "field", Short: "Manage custom task fields and their history"}
	if legacy {
		c.Use, c.Hidden = "know", true
	} else {
		c.AddCommand(newRemoveFieldCommand(store))
	}
	var set commandOptions
	var expect int
	var ref string
	write := &cobra.Command{Use: "set TASK KEY [VALUE]", Short: "Set a task field or source reference", Args: cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := taskID(args[0])
			if err != nil {
				return err
			}
			if !knowledgeKey.MatchString(args[1]) || expect < 0 {
				return errors.New("invalid field key or expected revision")
			}
			item := entity.Knowledge{Author: set.actor, Key: args[1], Ref: ref}
			if len(args) == 3 {
				item.Value = args[2]
			}
			if (len(args) == 3 && !validText(item.Value)) || (ref != "" && !validText(ref)) || (ref == "" && len(args) == 2) {
				return errors.New("provide a nonempty value or --ref")
			}
			var saved entity.Knowledge
			if legacy {
				saved, err = store.SetKnowledge(id, item, expect)
			} else {
				saved, err = store.WriteField(id, item, set.expect)
			}
			if err != nil {
				var conflict *repository.RevisionConflict
				if set.json && errors.As(err, &conflict) {
					return jsonConflict(cmd, err, conflict.Current)
				}
				return set.writeError(cmd, err)
			}
			return printer.New(cmd.OutOrStdout()).PrintKnowledgeEntry(saved, set.json)
		}}
	set.bind(write, "text")
	if legacy {
		set.actorFlag(write, "")
		write.Flags().IntVar(&expect, "expect", 0, "Current key revision (0 only creates a new key)")
	} else {
		set.actorFlag(write, "local")
		set.taskRevisionFlag(write)
	}
	write.Flags().StringVar(&ref, "ref", "", "Source or artifact reference")
	c.AddCommand(write, knowledgeReader(store, false), knowledgeReader(store, true))
	return c
}

func knowledgeReader(store repository.KnowledgeRepository, history bool) *cobra.Command {
	var o commandOptions
	verb, help := "ls", "Read current values"
	if history {
		verb, help = "history", "Read all revisions by key, oldest first"
	}
	c := &cobra.Command{
		Use: verb + " TASK [KEY]", Short: help, Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := taskID(args[0])
			if err != nil {
				return err
			}
			var key string
			if len(args) == 2 {
				key = args[1]
				if !knowledgeKey.MatchString(key) {
					return errors.New("invalid field key")
				}
			}
			items, err := store.Knowledge(id, key, history)
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintKnowledge(items, o.json)
		},
	}
	o.bind(c, "text")
	return c
}

func newContextCommand(store repository.KnowledgeRepository) *cobra.Command {
	var o commandOptions
	c := &cobra.Command{Use: "context TASK", Hidden: true, Short: "Read the current task, facts and thread status in one snapshot", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := taskID(args[0])
			if err != nil {
				return err
			}
			snapshot, err := store.Context(id)
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintContext(snapshot, o.json)
		}}
	o.bind(c, "text")
	return c
}

func newShowCommand(store repository.KnowledgeRepository) *cobra.Command {
	var o commandOptions
	c := &cobra.Command{Use: "show TASK", Short: "Show one task with notes, fields and discussion status", Args: cobra.ExactArgs(1)}
	o.bind(c, "text")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		id, err := taskID(args[0])
		if err != nil {
			return err
		}
		details, err := store.Show(id)
		if err != nil {
			return err
		}
		return printer.New(cmd.OutOrStdout()).PrintDetails(details, o.json)
	}
	return c
}

func newRemoveFieldCommand(store repository.KnowledgeRepository) *cobra.Command {
	var o commandOptions
	c := &cobra.Command{Use: "rm TASK KEY", Short: "Remove a field and keep its history", Args: cobra.ExactArgs(2)}
	o.bind(c, "text")
	o.actorFlag(c, "local")
	o.taskRevisionFlag(c)
	c.RunE = func(cmd *cobra.Command, args []string) error {
		id, err := taskID(args[0])
		if err != nil {
			return err
		}
		if !knowledgeKey.MatchString(args[1]) {
			return errors.New("invalid field key")
		}
		entry := entity.Knowledge{Key: args[1], Author: o.actor, Removed: true}
		saved, err := store.WriteField(id, entry, o.expect)
		if err != nil {
			return o.writeError(cmd, err)
		}
		return printer.New(cmd.OutOrStdout()).PrintKnowledgeEntry(saved, o.json)
	}
	return c
}
