package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kyleking/wavez/internal/api"
)

// A refusal on Models is shown there with a next step, stays off a thread
// opened afterwards, and an informational line is not drawn in the warn color.
func TestStatus_BelongsToTheScreenThatSetItAndNamesTheNextStep(t *testing.T) {
	t.Parallel()

	m := openedThread(t, &fakeClient{}, api.ThreadInfo{ID: "t1", Name: "fix-lock", Dir: "wavez"})
	m, _ = m.openModels()

	refusal := fmt.Errorf("%w: models: listing models: ollama: GET http://localhost:11434/api/tags", api.ErrDaemon)
	updated, _ := m.Update(connErrMsg{err: refusal})

	m, ok := updated.(Model)
	require.True(t, ok)

	out := m.renderModels()
	assert.Contains(t, out, "ollama is not answering")
	assert.Contains(t, strings.Join(m.statusRows(), ""), "38;5;203", "a problem is drawn as an error")
	assert.NotContains(t, out, "connection error")
	assert.NotContains(t, out, "GET http://")

	m, _ = m.openThread("t1")
	assert.NotContains(t, m.renderThread(), "ollama", "a thread opened afterwards carries nothing from Models")

	m.say("killed fix-lock")
	assert.NotContains(t, strings.Join(m.statusRows(), ""), "38;5;214", "information is not drawn in the warn color")
}
