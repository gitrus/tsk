package cmd

import (
	"fmt"
	"slices"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/pkg/timefmt"
	"github.com/kakengloh/tsk/repository"
)

func NewNotifyCommand(cr repository.ConfigRepository, tr repository.TaskRepository) *cobra.Command {
	notifyCmd := &cobra.Command{
		Use:   "notify",
		Short: "Notify on task due",
		RunE: func(cmd *cobra.Command, args []string) error {
			reminder, err := cr.GetReminder()
			if err != nil {
				return fmt.Errorf("failed to get reminders: %w", err)
			}

			var earliestReminderTime time.Duration
			remindInMinutes := make([]int, len(reminder.Time))

			for i, r := range reminder.Time {
				// Convert remind time to minute
				remindInMinutes[i] = int(r.Minutes())

				// Find earliest reminder time
				if r > earliestReminderTime {
					earliestReminderTime = r
				}
			}

			tasks, err := tr.ListTasksWithFilters(entity.TaskFilters{
				Due: earliestReminderTime,
			})
			if err != nil {
				return fmt.Errorf("failed to list tasks: %w", err)
			}

			now := time.Now()
			for _, t := range tasks {
				min := int(t.Due.Sub(now).Round(time.Minute).Minutes())
				if !slices.Contains(remindInMinutes, min) {
					continue
				}
				msg := timefmt.Relative(t.Due, now)
				if err := beeep.Alert(t.Title, msg, ""); err != nil {
					return fmt.Errorf("notify task %d: %w", t.ID, err)
				}
				cmd.Printf("Notified: %s\n", fmt.Sprintf("%s %s", t.Title, msg))
			}

			return nil
		},
	}

	return notifyCmd
}
