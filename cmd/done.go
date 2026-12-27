package cmd

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
	"github.com/kakengloh/tsk/util"
	"github.com/kakengloh/tsk/util/printer"
)

func NewDoneCommand(tr repository.TaskRepository) *cobra.Command {
	return &cobra.Command{
		Use:   "done",
		Short: "Mark task(s) as done",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pt := printer.New(cmd.OutOrStdout())

			ids := []int{}

			for _, arg := range args {
				id, err := strconv.Atoi(arg)
				if err != nil {
					continue
				}
				ids = append(ids, id)
			}

			res := tr.UpdateTaskStatus(entity.TaskStatusDone, ids...)

			titles := make([]string, len(res))
			for i, r := range res {
				titles[i] = r.Task.Title
			}
			padding := util.MaxLen(titles)

			var failures []error
			for _, r := range res {
				if r.Err == nil {
					pt.PrintStatusUpdate(r.Task.Title, r.FromStatus, r.ToStatus, padding)
				} else {
					failures = append(failures, r.Err)
				}
			}

			return errors.Join(failures...)
		},
	}
}

func newTeamDoneCommand(store taskStore) *cobra.Command {
	c := NewDoneCommand(store)
	personal := c.RunE
	var verified bool
	var actor string
	c.Flags().BoolVar(&verified, "verified", false, "Check evidence and close one shared task")
	c.Flags().StringVar(&actor, "as", "", "Coordinator name (defaults to TSK_AGENT_ID)")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		if !verified {
			if cmd.Flags().Changed("as") {
				return errors.New("--as requires --verified")
			}
			return personal(cmd, args)
		}
		if len(args) != 1 {
			return errors.New("--verified requires exactly one task")
		}
		id, err := messageTaskID(args[0])
		if err != nil {
			return err
		}
		if !cmd.Flags().Changed("as") {
			actor = os.Getenv("TSK_AGENT_ID")
		}
		if !agentName.MatchString(actor) {
			return errors.New("set TSK_AGENT_ID or --as to the coordinator name")
		}
		if _, err := store.CompleteVerified(id, actor); err != nil {
			return err
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "Task %d verified and done\n", id)
		return err
	}
	return c
}
