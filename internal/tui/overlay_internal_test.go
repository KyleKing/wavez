package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestDimOver_KeepsEveryRowTheTerminalWidthAroundWideRunes(t *testing.T) {
	t.Parallel()

	th := newTheme(true)
	//nolint:gosmopolitan // wide runes are the case under test
	base := strings.Join([]string{
		"日本語日本語日本語日本語日本語日本語日本語日本語",
		"\x1b[31mred\x1b[m 日本語 ascii 日本語 \x1b[1mbold\x1b[m 日本語日本語日本語日本語",
		"emoji 🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉🎉",
	}, "\n")

	const width = 48

	rows := strings.Split(base, "\n")
	for i := range rows {
		rows[i] = padRight(rows[i], width)
	}

	base = strings.Join(rows, "\n")

	for box := range 5 {
		top := strings.Repeat("┌"+strings.Repeat("─", box)+"┐\n", 3)

		out := dimOver(base, strings.TrimSuffix(top, "\n"), width, 3, th)
		for _, line := range strings.Split(out, "\n") {
			assert.Equal(t, width, ansi.StringWidth(line), "box width %d: %q", box+2, line)
		}

		assert.NotContains(t, out, "\x1b[31m", "the live screen's color does not survive the dimming")
	}
}
