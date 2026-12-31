package cmd

import (
	"cmp"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/repository"
)

var participantName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]*$")

func validText(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) < 0
}

func taskID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil || id < 1 {
		return 0, errors.New("task ID must be a positive integer")
	}
	return id, nil
}

type commandOptions struct {
	format       string
	json         bool
	actor, label string
	fallback     string
	expect       *int
}

func (o *commandOptions) bind(c *cobra.Command, plain string) {
	c.Flags().BoolVar(&o.json, "json", false, "Print JSON")
	c.Flags().StringVarP(&o.format, "format", "f", plain, "Output format ("+plain+" or json)")
	c.PreRunE = func(cmd *cobra.Command, _ []string) error {
		if o.format != "json" && o.format != plain {
			return errors.New("format must be " + plain + " or json")
		}
		if o.json && cmd.Flags().Changed("format") && o.format != "json" {
			return errors.New("conflicting output formats")
		}
		o.json = o.json || o.format == "json"
		if o.expect != nil {
			if !cmd.Flags().Changed("expect") {
				o.expect = nil
			} else if *o.expect < 0 {
				return errors.New("expected task revision must be nonnegative")
			}
		}
		if cmd.Flags().Changed("label") && !participantName.MatchString(o.label) {
			return errors.New("label must be a single name")
		}
		if cmd.Flags().Lookup("as") != nil {
			if !cmd.Flags().Changed("as") {
				o.actor = cmp.Or(os.Getenv("TSK_ACTOR"), o.fallback)
			}
			if !participantName.MatchString(o.actor) || strings.HasSuffix(o.actor, ".") {
				return errors.New("set TSK_ACTOR or --as to a valid participant name")
			}
		}
		return nil
	}
}

func (o *commandOptions) actorFlag(c *cobra.Command, fallback string) {
	o.fallback = fallback
	c.Flags().StringVar(&o.actor, "as", "", "Participant name (defaults to TSK_ACTOR)")
}

func (o *commandOptions) labelFlag(c *cobra.Command) {
	c.Flags().StringVar(&o.label, "label", "", "Optional label, for example question or budget")
}

func jsonConflict(cmd *cobra.Command, err error, current any) error {
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	if e := json.NewEncoder(cmd.ErrOrStderr()).Encode(map[string]any{"error": "revision_conflict", "current": current}); e != nil {
		return e
	}
	return err
}

func (o *commandOptions) taskRevisionFlag(c *cobra.Command) {
	o.expect = c.Flags().Int("expect", 0, "Only write if the task revision from show still matches")
}

func (o *commandOptions) writeError(cmd *cobra.Command, err error) error {
	var conflict *repository.TaskConflict
	if o.json && errors.As(err, &conflict) {
		return jsonConflict(cmd, err, conflict)
	}
	return err
}
