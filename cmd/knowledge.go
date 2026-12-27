package cmd

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
	"github.com/kakengloh/tsk/util/printer"
)

var knowledgeKey = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_./-]*$")

func validText(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) < 0
}

type teamOptions struct {
	actor, format string
	json          bool
}

func (o *teamOptions) bind(c *cobra.Command, write bool) {
	c.Flags().BoolVar(&o.json, "json", false, "Print JSON")
	c.Flags().StringVarP(&o.format, "format", "f", "text", "Output format (text or json)")
	if write {
		c.Flags().StringVar(&o.actor, "as", "", "Participant name (defaults to TSK_AGENT_ID)")
	}
	c.PreRunE = func(_ *cobra.Command, _ []string) error {
		if o.format != "json" && o.format != "text" {
			return errors.New("format must be text or json")
		}
		o.json = o.json || o.format == "json"
		if write {
			if !c.Flags().Changed("as") {
				o.actor = os.Getenv("TSK_AGENT_ID")
			}
			if !agentName.MatchString(o.actor) {
				return errors.New("set TSK_AGENT_ID or --as to a valid participant name")
			}
		}
		return nil
	}
}

func newKnowCommand(store repository.KnowledgeRepository) *cobra.Command {
	c := &cobra.Command{Use: "know", Short: "Manage current task facts and their history"}
	var set, ls teamOptions
	var expect int
	var ref, key string
	var history bool
	write := &cobra.Command{Use: "set TASK KEY [VALUE]", Short: "Create a fact or replace a known revision", Args: cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			if !knowledgeKey.MatchString(args[1]) || expect < 0 {
				return errors.New("invalid knowledge key or expected revision")
			}
			item := entity.Knowledge{Author: set.actor, Key: args[1], Ref: ref}
			if len(args) == 3 {
				item.Value = args[2]
			}
			if (len(args) == 3 && !validText(item.Value)) || (ref != "" && !validText(ref)) || (ref == "" && len(args) == 2) {
				return errors.New("provide a nonempty value or --ref")
			}
			saved, err := store.SetKnowledge(id, item, expect)
			if err != nil {
				var conflict *repository.RevisionConflict
				if set.json && errors.As(err, &conflict) {
					cmd.SilenceUsage = true
					cmd.SilenceErrors = true
					if e := json.NewEncoder(cmd.ErrOrStderr()).Encode(map[string]any{"error": "revision_conflict", "current": conflict.Current}); e != nil {
						return e
					}
				}
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintKnowledgeEntry(saved, set.json)
		}}
	set.bind(write, true)
	write.Flags().StringVar(&ref, "ref", "", "Source or artifact reference")
	write.Flags().IntVar(&expect, "expect", 0, "Current key revision (0 only creates a new key)")
	list := &cobra.Command{Use: "ls TASK", Short: "Read task knowledge", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			items, err := store.Knowledge(id, key, history)
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintKnowledge(items, ls.json)
		}}
	ls.bind(list, false)
	list.Flags().StringVar(&key, "key", "", "Only include this key")
	list.Flags().BoolVar(&history, "history", false, "Include prior revisions in key order")
	c.AddCommand(write, list)
	return c
}

func newResolveCommand(store repository.KnowledgeRepository) *cobra.Command {
	var o teamOptions
	var ref string
	c := &cobra.Command{Use: "resolve QUESTION_ID", Short: "Close an open question without removing the conversation", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseUint(args[0], 10, 64)
			if err != nil || id == 0 {
				return errors.New("expected a positive question ID")
			}
			if ref != "" && !validText(ref) {
				return errors.New("invalid reference")
			}
			m, err := store.ResolveQuestion(id, entity.Resolution{Author: o.actor, Ref: ref})
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintMessage(m, o.json)
		}}
	o.bind(c, true)
	c.Flags().StringVar(&ref, "ref", "", "Answer or decision reference")
	return c
}

func newContextCommand(store repository.KnowledgeRepository) *cobra.Command {
	var o teamOptions
	c := &cobra.Command{Use: "context TASK", Short: "Read the current task, facts and open questions in one snapshot", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			snapshot, err := store.Context(id)
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintContext(snapshot, o.json)
		}}
	o.bind(c, false)
	return c
}
