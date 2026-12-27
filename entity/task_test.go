package entity_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
)

func TestTaskPriorityDisplayName(t *testing.T) {
	for _, tc := range []struct {
		value       entity.TaskPriority
		label, wire string
	}{
		{entity.TaskPriorityLow, "Low", "low"},
		{entity.TaskPriorityMedium, "Medium", "medium"},
		{entity.TaskPriorityHigh, "High", "high"},
		{entity.TaskPriorityNone, "", ""}, {-1, "", ""},
	} {
		require.Equal(t, tc.label, tc.value.DisplayName())
		require.Equal(t, tc.wire, tc.value.String())
	}
}

func TestTaskStatusDisplayName(t *testing.T) {
	for _, tc := range []struct {
		value       entity.TaskStatus
		label, wire string
	}{
		{entity.TaskStatusTodo, "Todo", "todo"},
		{entity.TaskStatusDoing, "Doing", "doing"},
		{entity.TaskStatusDone, "Done", "done"},
		{entity.TaskStatusNone, "", ""}, {-1, "", ""},
	} {
		require.Equal(t, tc.label, tc.value.DisplayName())
		require.Equal(t, tc.wire, tc.value.String())
	}
}
