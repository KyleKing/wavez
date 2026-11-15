package tui

import (
	"errors"
	"strings"

	"github.com/kyleking/wavez/internal/api"
)

// statusLine is the one-line result of the last action. It belongs to the
// screen that set it and is drawn only there, so a failure on Models does
// not follow the reader onto a thread.
type statusLine struct {
	text    string
	screen  screenKind
	problem bool
}

func (m *Model) say(text string) {
	m.status = statusLine{text: text, screen: m.top()}
}

func (m *Model) sayProblem(text string) {
	m.status = statusLine{text: text, screen: m.top(), problem: true}
}

func (m *Model) clearStatus() { m.status = statusLine{} }

// statusRows is the status as the screen's frame draws it: empty unless the
// current screen set it. A problem is drawn as an error and anything else
// as plain information, since only a problem is a reason to look twice.
func (m Model) statusRows() []string {
	if m.status.text == "" || m.status.screen != m.top() {
		return nil
	}

	style := m.th.statusInfo
	if m.status.problem {
		style = m.th.statusErr
	}

	return []string{style.Render(truncate(m.status.text, m.width-boxPad))}
}

// explainDaemonError turns what the daemon or the connection returned into
// what the reader can do about it. A nil error is a clean close.
func explainDaemonError(err error) string {
	if err == nil {
		return "wavezd stopped: start it again, then relaunch wavez"
	}

	if errors.Is(err, api.ErrDaemon) {
		return explainRefusal(strings.TrimPrefix(err.Error(), api.ErrDaemon.Error()+": "))
	}

	if strings.Contains(err.Error(), "deadline exceeded") {
		return "wavezd did not answer in time: press the key again"
	}

	return "lost wavezd (" + err.Error() + "): restart it, then relaunch wavez"
}

// explainRefusal rewrites a reason the daemon sent with a command it would
// not run.
func explainRefusal(reason string) string {
	if strings.Contains(reason, "ollama") {
		return "ollama is not answering: start it with `ollama serve`, then reopen models with M"
	}

	return reason
}
