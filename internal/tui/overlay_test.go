package tui_test

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kyleking/wavez/internal/api"
	"github.com/kyleking/wavez/internal/tui"
)

func TestModals_DrawOverTheDimmedLiveScreen(t *testing.T) {
	t.Parallel()

	threads := sampleThreads()[:1]
	threads[0].Checkpoint = "op-abc"

	modals := map[string][]tea.Msg{
		"help":    {pressHelp},
		"palette": {keyPress(':')},
		"compose": {composeKey()},
		"restore": {api.Reply{Kind: api.RepRestore, Restore: &api.Restore{
			ThreadID: "t1", Checkpoint: "op-abc", Summary: "a.go | 2 +-\n1 files changed\n",
		}}},
	}

	for name, msgs := range modals {
		for _, sz := range []struct{ width, height int }{{80, 24}, {100, 30}, {140, 40}} {
			t.Run(fmt.Sprintf("%s/%dx%d", name, sz.width, sz.height), func(t *testing.T) {
				t.Parallel()

				m := openThread(t, newSized(t, tui.Options{NoColor: true}, sz.width, sz.height), threads)
				out := apply(t, m, msgs...).View().Content
				plain := plainText(out)
				lines := strings.Split(plain, "\n")

				assert.LessOrEqual(t, len(lines), sz.height, "the modal stays inside the terminal")
				assert.Contains(t, lines[0], "fix-lock-timeout", "the live screen's title still shows")
				assert.Contains(t, out, "\x1b[2m", "the live screen is dimmed with the faint attribute")
				assert.Contains(t, plain, "└", "the modal keeps its bottom border and footer")

				for _, l := range lines {
					require.LessOrEqual(t, lipgloss.Width(l), sz.width)
				}
			})
		}
	}
}
