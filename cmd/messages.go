package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
	"github.com/kakengloh/tsk/util/printer"
)

func newMessageCommand(store repository.MessageRepository) *cobra.Command {
	var o commandOptions

	c := &cobra.Command{
		Use: "msg TASK TEXT", Short: "Post a message and mention participants with @name",
		Example: "  tsk msg 1 '@sam Which cases should we cover?' --label question\n  tsk msg 1 '@lee Cover retries.' --as sam",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := taskID(args[0])
			if err != nil {
				return err
			}
			body := strings.TrimSpace(args[1])
			if !validText(body) {
				return errors.New("message must contain valid text without terminal control characters")
			}
			m, err := store.PostMessage(entity.Message{TaskID: id, Author: o.actor, Label: o.label, Body: body})
			if err != nil {
				return fmt.Errorf("post message: %w", err)
			}
			return printer.New(cmd.OutOrStdout()).PrintMessage(m, o.json)
		},
	}
	o.bind(c, "text")
	o.actorFlag(c, "local")
	o.labelFlag(c)
	return c
}

func readerFlags(c *cobra.Command, o *commandOptions) *uint64 {
	o.bind(c, "text")
	o.labelFlag(c)
	return c.Flags().Uint64("after", 0, "Only messages with IDs greater than this ID")
}

func newThreadCommand(store repository.MessageRepository) *cobra.Command {
	var o commandOptions
	c := &cobra.Command{Use: "thread TASK", Short: "Read task discussion and thread status", Args: cobra.ExactArgs(1)}
	c.AddCommand(newDiscussionCommand(store))
	after := readerFlags(c, &o)
	history := c.Flags().Bool("history", false, "Include all thread status changes")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		id, err := taskID(args[0])
		if err != nil {
			return err
		}
		thread, err := store.Thread(id, repository.MessageFilter{Label: o.label, After: *after}, *history)
		if err != nil {
			return fmt.Errorf("read thread: %w", err)
		}
		return printer.New(cmd.OutOrStdout()).PrintThread(thread, o.json)
	}
	return c
}

func newInboxCommand(store repository.MessageRepository) *cobra.Command {
	var o commandOptions
	c := &cobra.Command{Use: "inbox", Short: "Read messages mentioning you across tasks", Args: cobra.NoArgs}
	after := readerFlags(c, &o)
	o.actorFlag(c, "local")
	c.RunE = func(cmd *cobra.Command, _ []string) error {
		messages, err := store.Inbox(o.actor, repository.MessageFilter{Label: o.label, After: *after})
		if err != nil {
			return fmt.Errorf("read inbox: %w", err)
		}
		return printer.New(cmd.OutOrStdout()).PrintMessages(messages, o.json)
	}
	return c
}

func newResolveCommand(store repository.MessageRepository) *cobra.Command {
	var o commandOptions
	c := &cobra.Command{Use: "resolve TASK", Hidden: true, Short: "Resolve a task's discussion until the next message", Args: cobra.ExactArgs(1)}
	o.bind(c, "text")
	o.actorFlag(c, "")
	revision := c.Flags().Uint64("expect", 0, "Resolve only if the thread is still at this revision")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		id, err := taskID(args[0])
		if err != nil {
			return err
		}
		var expect *uint64
		if cmd.Flags().Changed("expect") {
			expect = revision
		}
		state, err := store.ResolveThread(id, o.actor, expect)
		if err != nil {
			var conflict *repository.ThreadConflict
			if o.json && errors.As(err, &conflict) {
				return jsonConflict(cmd, err, conflict.Current)
			}
			return err
		}
		return printer.New(cmd.OutOrStdout()).PrintThreadState(state, o.json)
	}
	return c
}

func newDiscussionCommand(store repository.MessageRepository) *cobra.Command {
	var o commandOptions
	c := &cobra.Command{Use: "resolve TASK", Short: "Resolve the discussion without changing task status", Args: cobra.ExactArgs(1)}
	o.bind(c, "text")
	o.actorFlag(c, "local")
	o.taskRevisionFlag(c)
	c.RunE = func(cmd *cobra.Command, args []string) error {
		id, err := taskID(args[0])
		if err != nil {
			return err
		}
		result, err := store.ResolveDiscussion(id, o.actor, o.expect)
		if err != nil {
			return o.writeError(cmd, err)
		}
		return printer.New(cmd.OutOrStdout()).PrintDiscussion(result, o.json)
	}
	return c
}
