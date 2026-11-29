package tui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The footer drops from the tail, and help and quit-or-back are pinned ahead
// of every verb so a narrow terminal never loses the way out.
func TestScheduleHintsDropByPriority(t *testing.T) {
	t.Parallel()

	full := footerHints(scheduleHints(false, false), 80)
	narrow := footerHints(scheduleHints(false, false), 20)

	assert.Contains(t, full, "[enter]open")
	assert.Contains(t, narrow, "[?]help [q]back")
	assert.NotContains(t, narrow, "[enter]open")
}
