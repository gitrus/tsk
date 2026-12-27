package cmd

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
	"github.com/kakengloh/tsk/util/printer"
)

var agentName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]*$")
var messageKinds = []string{"message", "question", "idea", "finding", "decision"}

type messageOptions struct {
	actor  string
	kind   string
	format string
}

func (o *messageOptions) flags(c *cobra.Command, identity bool) {
	if identity {
		actor := os.Getenv("TSK_AGENT_ID")
		if actor == "" {
			actor = "human"
		}
		c.Flags().StringVar(&o.actor, "as", actor, "Participant name (defaults to TSK_AGENT_ID or human)")
	}
	c.Flags().StringVarP(&o.format, "format", "f", "text", "Output format (text or json)")
	c.Flags().StringVar(&o.kind, "kind", o.kind, strings.Join(messageKinds, ", "))
	c.PreRunE = func(cmd *cobra.Command, _ []string) error {
		if identity && !agentName.MatchString(o.actor) {
			return fmt.Errorf("invalid participant name %q", o.actor)
		}
		if o.format != "text" && o.format != "json" {
			return errors.New("format must be text or json")
		}
		if cmd.Flags().Changed("kind") && !slices.Contains(messageKinds, o.kind) {
			return fmt.Errorf("invalid message kind %q", o.kind)
		}
		return nil
	}
}

func messageTaskID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id < 1 {
		return 0, errors.New("task ID must be a positive integer")
	}
	return id, nil
}

func newMessageCommand(store repository.MessageRepository) *cobra.Command {
	o := messageOptions{kind: "message"}
	var to []string
	var reply uint64
	c := &cobra.Command{
		Use: "msg TASK TEXT", Short: "Post a message or reply to a task thread",
		Example: "  tsk msg 1 'Which cases should we cover?' --kind question --to astra,opus\n  tsk msg 1 'Cover retries.' --reply-to 1 --as astra",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			if cmd.Flags().Changed("reply-to") && reply == 0 {
				return errors.New("reply-to must be a positive message ID")
			}
			if cmd.Flags().Changed("to") && len(to) == 0 {
				return errors.New("missing recipient")
			}
			for _, name := range to {
				if !agentName.MatchString(name) {
					return fmt.Errorf("invalid recipient %q", name)
				}
			}
			body := strings.TrimSpace(args[1])
			if body == "" || !utf8.ValidString(body) || strings.IndexFunc(body, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) >= 0 {
				return errors.New("message must contain valid text without terminal control characters")
			}
			m, err := store.PostMessage(entity.Message{TaskID: id, Author: o.actor, To: to, ReplyTo: reply, Kind: o.kind, Body: body})
			if err != nil {
				return fmt.Errorf("post message: %w", err)
			}
			return printer.New(cmd.OutOrStdout()).PrintMessage(m, o.format == "json")
		},
	}
	o.flags(c, true)
	c.Flags().StringSliceVar(&to, "to", nil, "Notify named inboxes (comma-separated, visible to everyone)")
	c.Flags().Uint64Var(&reply, "reply-to", 0, "Parent message ID on this task (defaults recipients to its author)")
	return c
}

func newThreadCommand(store repository.MessageRepository) *cobra.Command {
	c := &cobra.Command{Use: "thread TASK", Short: "Read the conversation on a task", Args: cobra.ExactArgs(1)}
	bindMessageReader(c, store, false)
	return c
}

func newInboxCommand(store repository.MessageRepository) *cobra.Command {
	c := &cobra.Command{Use: "inbox", Short: "Read messages addressed to you across tasks", Args: cobra.NoArgs}
	bindMessageReader(c, store, true)
	return c
}

func bindMessageReader(c *cobra.Command, store repository.MessageRepository, inbox bool) {
	var o messageOptions
	var after uint64
	o.flags(c, inbox)
	c.Flags().Uint64Var(&after, "after", 0, "Only messages with IDs greater than this ID")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		filter := repository.MessageFilter{Kind: o.kind, After: after, Recipient: o.actor}
		if !inbox {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			filter.TaskID = id
		}
		messages, err := store.Messages(filter)
		if err != nil {
			return fmt.Errorf("read messages: %w", err)
		}
		return printer.New(cmd.OutOrStdout()).PrintMessages(messages, o.format == "json")
	}
}
