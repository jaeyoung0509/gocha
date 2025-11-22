package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	primaryColor   = lipgloss.Color("#7D56F4") // Purple
	secondaryColor = lipgloss.Color("#5A3EAE") // Darker Purple
	textColor      = lipgloss.Color("#FFFFFF")
	subtleColor    = lipgloss.Color("#626262")
	errorColor     = lipgloss.Color("#FF5555")

	// Layout
	appStyle = lipgloss.NewStyle().Padding(0) // Full width/height

	// Chat Bubbles
	// AI Message: Solid purple block
	aiStyle = lipgloss.NewStyle().
		Background(primaryColor).
		Foreground(textColor).
		Padding(1, 2).
		Margin(1, 0)
		// Width is set dynamically

	// User Message: Simple text with distinct header
	userStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Padding(0, 1).
			Margin(1, 0)

	// Senders
	senderNameStyle = lipgloss.NewStyle().
			Foreground(subtleColor).
			Bold(true).
			MarginLeft(1)

	// Logo
	logoStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Margin(1, 0, 1, 2)

	// Input
	inputStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Margin(0, 1) // Removed border

	// Status Bar
	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("#1A1A1A")).
			Foreground(lipgloss.Color("#888888"))

	modeStyle = lipgloss.NewStyle().
			Background(primaryColor).
			Foreground(textColor).
			Padding(0, 1).
			Bold(true)

	// Autocomplete
	suggestionStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	selectedSuggestionStyle = lipgloss.NewStyle().
				Foreground(primaryColor).
				Bold(true)

	unselectedSuggestionStyle = lipgloss.NewStyle().
					Padding(0, 1)
)
