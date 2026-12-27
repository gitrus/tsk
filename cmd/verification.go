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

func newShareCommand(store repository.VerificationRepository) *cobra.Command {
	var o teamOptions
	var repos []string
	var tester string
	c := &cobra.Command{
		Use:   "share TASK --repos OWNER[,OWNER] --tester NAME",
		Short: "Require independent verification for a task you coordinate",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			if !agentName.MatchString(tester) {
				return errors.New("provide a valid --tester name")
			}
			team := entity.Team{Coordinator: o.actor, Tester: tester, Repos: map[string]string{}}
			for _, name := range repos {
				if !agentName.MatchString(name) {
					return fmt.Errorf("invalid code owner %q", name)
				}
				if _, exists := team.Repos[name]; exists {
					return fmt.Errorf("duplicate code owner %q", name)
				}
				team.Repos[name] = ""
			}
			v, err := store.Share(id, team)
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintVerification(v, o.json)
		}}
	o.bind(c, true)
	c.Flags().StringSliceVar(&repos, "repos", nil, "Code repository owners, including the coordinator")
	c.Flags().StringVar(&tester, "tester", "", "Independent test repository owner")
	return c
}

func newSubmitCommand(store repository.VerificationRepository) *cobra.Command {
	var o teamOptions
	var expected string
	c := &cobra.Command{
		Use: "submit TASK COMMIT", Short: "Submit your code revision for testing", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			v, err := store.Submit(id, o.actor, strings.ToLower(args[1]), strings.ToLower(expected))
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintVerification(v, o.json)
		}}
	o.bind(c, true)
	c.Flags().StringVar(&expected, "expect", "", "Previous full commit ID when replacing a submission")
	return c
}

func newVerifyCommand(store repository.VerificationRepository) *cobra.Command {
	var o teamOptions
	var tested []string
	var suite, report string
	c := &cobra.Command{
		Use:   "verify TASK pass|fail --tested OWNER=COMMIT --suite COMMIT --report REF",
		Short: "Record the exact revisions tested and the result", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			if !validText(report) {
				return errors.New("provide a valid --report reference")
			}
			e := entity.Evidence{Tester: o.actor, Result: args[1], Suite: strings.ToLower(suite), Report: report, Tested: map[string]string{}}
			for _, pair := range tested {
				name, commit, ok := strings.Cut(pair, "=")
				commit = strings.ToLower(commit)
				if !ok || !agentName.MatchString(name) || !entity.ValidCommit(commit) {
					return errors.New("--tested requires owner=full-commit-id")
				}
				if _, exists := e.Tested[name]; exists {
					return fmt.Errorf("duplicate tested repository %q", name)
				}
				e.Tested[name] = commit
			}
			v, err := store.Verify(id, e)
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintVerification(v, o.json)
		}}
	o.bind(c, true)
	c.Flags().StringSliceVar(&tested, "tested", nil, "Actual code commits tested, one owner=commit per repo")
	c.Flags().StringVar(&suite, "suite", "", "Full test repository commit ID")
	c.Flags().StringVar(&report, "report", "", "Test report path or URL")
	return c
}

func newEvidenceCommand(store repository.VerificationRepository) *cobra.Command {
	var o teamOptions
	c := &cobra.Command{Use: "evidence TASK", Short: "List immutable verification reports, oldest first", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := messageTaskID(args[0])
			if err != nil {
				return err
			}
			history, err := store.EvidenceHistory(id)
			if err != nil {
				return err
			}
			return printer.New(cmd.OutOrStdout()).PrintEvidence(history, o.json)
		}}
	o.bind(c, false)
	return c
}
