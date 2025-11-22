package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	// Logo
	logo := logoStyle.Render("🍵 gotea")

	// Chat History
	chatView := m.viewport.View()

	// Input Area
	inputView := inputStyle.Render(m.textarea.View())

	// Status Bar
	mode := "PLANNING (Architect)"
	if m.currentMode == "coder" {
		mode = "CODING"
	}
	statusLeft := modeStyle.Render(mode)

	var statusText string
	if m.loading {
		statusText = fmt.Sprintf("%s Thinking...", m.spinner.View())
	} else {
		statusText = "Ctrl+C to Quit"
	}

	// Calculate remaining width for status bar
	statusWidth := m.width - lipgloss.Width(statusLeft)
	if statusWidth < 0 {
		statusWidth = 0
	}
	statusRight := statusBarStyle.Width(statusWidth).Render(statusText)

	statusBar := lipgloss.JoinHorizontal(lipgloss.Top, statusLeft, statusRight)

	// Autocomplete Popup
	var popup string
	if m.suggestionMode && len(m.filtered) > 0 {
		var s strings.Builder
		for i, f := range m.filtered {
			if i > 5 {
				s.WriteString(unselectedSuggestionStyle.Render("..."))
				break
			}
			if i == m.selectedIndex {
				s.WriteString(selectedSuggestionStyle.Render(f))
			} else {
				s.WriteString(unselectedSuggestionStyle.Render(f))
			}
			s.WriteString("\n")
		}
		popup = suggestionStyle.Render(s.String())
	}

	// Combine views
	// We use JoinVertical to stack them with some spacing
	mainView := lipgloss.JoinVertical(
		lipgloss.Left,
		logo,
		chatView,
		popup,
		inputView,
		statusBar,
	)

	// Ensure the app fills the height or has a nice margin
	return appStyle.Width(m.width).Render(mainView)
}
