package repository

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
)

func TestReadStoredMessageLabels(t *testing.T) {
	for _, test := range []struct {
		record, label string
	}{
		{`{"kind":"message"}`, ""},
		{`{"kind":"question"}`, "question"},
		{`{"kind":"finding"}`, "finding"},
		{`{"label":"message"}`, "message"},
		{`{"label":"budget","kind":"idea"}`, "budget"},
	} {
		var message entity.Message
		require.NoError(t, decodeMessage([]byte(test.record), &message))
		require.Equal(t, test.label, message.Label, test.record)
	}
}
