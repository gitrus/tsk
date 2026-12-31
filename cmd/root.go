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
	rootCmd.AddCommand(NewDoneCommand(tr))
	// tsk mod
	rootCmd.AddCommand(NewModCommand(tr))
	// tsk rm
	rootCmd.AddCommand(NewRmCommand(tr))
	// tsk board
	rootCmd.AddCommand(NewBoardCommand(tr))
	// tsk note
	rootCmd.AddCommand(NewNoteCommand(tr))
	rootCmd.AddCommand(newMessageCommand(tr), newThreadCommand(tr), newInboxCommand(tr))
	rootCmd.AddCommand(newShowCommand(tr), newFieldCommand(tr, false))
	// Earlier builds used per-key and per-thread expectations. Never reinterpret them.
	rootCmd.AddCommand(newFieldCommand(tr, true), newResolveCommand(tr), newContextCommand(tr))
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
