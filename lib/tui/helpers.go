package tui

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

func actionFailureCause(sink string) string {
	for _, line := range strings.Split(sink, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var v struct {
			Error          string `json:"error"`
			Message        string `json:"message"`
			SupersedeError string `json:"supersede_error"`
		}
		if err := json.Unmarshal([]byte(line), &v); err != nil {
			continue
		}
		switch {
		case v.Error != "" && v.Message != "":
			return v.Error + ": " + v.Message
		case v.Message != "":
			return v.Message
		case v.Error != "":
			return v.Error
		case v.SupersedeError != "":
			return v.SupersedeError
		}
	}
	return ""
}

func actionFailedStatus(action, subj string, code int, cause string) string {
	if cause == "" {
		cause = fmt.Sprintf("exit %d", code)
	}
	return fmt.Sprintf("%s %s failed: %s", action, subj, cause)
}

func resetEmptyFilter(l *list.Model) {
	if l.FilterState() == list.FilterApplied && len(l.VisibleItems()) == 0 {
		l.ResetFilter()
	}
}

func pendingListHeight(height int) int {
	chrome := 6
	if lowHeight(height) {
		chrome = 1
	}
	h := height - chrome
	if h < 1 {
		h = 1
	}
	return h
}

func wrapDetailBody(width int, body string) string {
	w := 78
	if width > 0 {
		w = width - 2
	}
	if w < 1 {
		w = 1
	}
	return lipgloss.NewStyle().Width(w).Render(body)
}

func keyHint(width int, full, short string) string {
	if width > 0 && width <= 40 {
		return short
	}
	return full
}

func wrapHint(width int, s string) string {
	if width <= 0 {
		return s
	}
	return lipgloss.NewStyle().Width(width).Render(s)
}
