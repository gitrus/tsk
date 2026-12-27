package cmd

import (
	"github.com/spf13/cobra"

	"github.com/kakengloh/tsk/repository"
)

var rootCmd *cobra.Command

func NewRootCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tsk",
		Short: "tsk is a terminal task management app with an emphasis on simplicity, efficiency and ease of use",
	}
}

type taskStore interface {
	repository.TaskRepository
	repository.MessageRepository
	repository.KnowledgeRepository
	repository.VerificationRepository
}

func Init(cr repository.ConfigRepository, tr taskStore) {
	rootCmd = NewCommand(cr, tr)
}

// NewCommand returns the complete CLI with fresh flag state for each invocation.
func NewCommand(cr repository.ConfigRepository, tr taskStore) *cobra.Command {
	rootCmd := NewRootCommand()
	// tsk ls
	rootCmd.AddCommand(NewLsCommand(tr))
	// tsk new
	rootCmd.AddCommand(NewNewCommand(tr))
	// tsk todo
	rootCmd.AddCommand(NewTodoCommand(tr))
	// tsk doing
	rootCmd.AddCommand(NewDoingCommand(tr))
	// tsk done
	rootCmd.AddCommand(newTeamDoneCommand(tr))
	// tsk mod
	rootCmd.AddCommand(NewModCommand(tr))
	// tsk rm
	rootCmd.AddCommand(NewRmCommand(tr))
	// tsk board
	rootCmd.AddCommand(NewBoardCommand(tr))
	// tsk cmt
	rootCmd.AddCommand(NewNoteCommand(tr))
	rootCmd.AddCommand(newMessageCommand(tr), newThreadCommand(tr), newInboxCommand(tr))
	rootCmd.AddCommand(newKnowCommand(tr), newResolveCommand(tr), newContextCommand(tr))
	rootCmd.AddCommand(newShareCommand(tr), newSubmitCommand(tr), newVerifyCommand(tr), newEvidenceCommand(tr))
	// tsk clean
	rootCmd.AddCommand(NewCleanCommand())
	// tsk notify
	rootCmd.AddCommand(NewNotifyCommand(cr, tr))
	// tsk reminder
	rootCmd.AddCommand(NewReminderCommand(cr))
	return rootCmd
}

func Execute() error {
	return rootCmd.Execute()
}
