package ui

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"gotea/internal/usecase"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

// ConversationMessage represents a single message in the conversation history
type ConversationMessage struct {
	Role    string // "user" or "assistant"
	Content string
}

type Model struct {
	viewport        viewport.Model
	textarea        textarea.Model
	spinner         spinner.Model
	chatUseCase     *usecase.ChatUseCase
	messages        []string
	err             error
	ready           bool
	loading         bool
	currentMode     string // "architect" or "coder"
	width           int
	height          int
	currentResponse string
	renderer        *glamour.TermRenderer

	// Conversation history for AI context
	conversationHistory []ConversationMessage

	// Autocomplete state
	suggestionMode bool
	suggestions    []string
	filtered       []string
	selectedIndex  int
	filterText     string
}

func InitialModel(uc *usecase.ChatUseCase) Model {
	ta := textarea.New()
	ta.Placeholder = "Send a message... (Type @ to mention files)"
	ta.Focus()

	ta.Prompt = "┃ "
	ta.CharLimit = 0 // No limit

	// Remove cursor line styling
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.ShowLineNumbers = false

	vp := viewport.New(0, 0) // Width/Height set in Update
	vp.SetContent("Welcome to AI Coding CLI!\nType a message and press Enter.\nType @ to select files.\n")

	// Load initial file list
	files, _ := listFiles(".")

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	welcomeMsg := "Welcome to AI Coding CLI!\nType a message and press Enter.\nType @ to select files."
	// We can style this too if we want, but plain text is fine for now or maybe a system style.
	// Let's just add it as a string.

	// Initialize Glamour renderer
	r, _ := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(80), // Initial width, will be updated
	)

	return Model{
		textarea:      ta,
		messages:      []string{welcomeMsg},
		viewport:      vp,
		spinner:       s,
		chatUseCase:   uc,
		currentMode:   "architect",
		renderer:      r,
		suggestions:   files,
		filtered:      files,
		selectedIndex: 0,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, m.spinner.Tick)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
		spCmd tea.Cmd
	)

	// Handle suggestion mode navigation
	if m.suggestionMode {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.Type {
			case tea.KeyUp:
				if m.selectedIndex > 0 {
					m.selectedIndex--
				}
				return m, nil
			case tea.KeyDown:
				if m.selectedIndex < len(m.filtered)-1 {
					m.selectedIndex++
				}
				return m, nil
			case tea.KeyEnter:
				// Select item
				if len(m.filtered) > 0 {
					selected := m.filtered[m.selectedIndex]
					// Replace the filter text with selected file
					val := m.textarea.Value()
					// Find the last @
					// We need to be careful with cursor position here, but for now simple replacement
					// Re-calculating cursor logic from before would be best, but let's stick to simple for this chunk
					// Assuming cursor is at end or we just find last @
					lastAt := strings.LastIndex(val, "@")
					if lastAt != -1 {
						m.textarea.SetValue(val[:lastAt] + "@" + selected + " ")
						m.textarea.SetCursor(len(m.textarea.Value()))
					}
				}
				m.suggestionMode = false
				m.filterText = ""
				return m, nil
			case tea.KeyEsc:
				m.suggestionMode = false
				m.filterText = ""
				return m, nil
			}
		}
	}

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)
	m.spinner, spCmd = m.spinner.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyShiftTab:
			if m.currentMode == "architect" {
				m.currentMode = "coder"
			} else {
				m.currentMode = "architect"
			}
			return m, nil
		case tea.KeyEnter:
			if m.suggestionMode {
				// Select suggestion
				if len(m.filtered) > 0 {
					selected := m.filtered[m.selectedIndex]
					// Insert selected file into textarea
					val := m.textarea.Value()
					// Simple approach: Append the selected file
					m.textarea.SetValue(val + selected)
					// We should ideally place it at the cursor, but appending is safer for now
					m.textarea.SetCursor(len(val + selected))
				}
				m.suggestionMode = false
				return m, nil
			}

			// Check for slash commands
			val := m.textarea.Value()
			if strings.HasPrefix(val, "/") {
				parts := strings.Fields(val)
				cmd := parts[0]

				// Handle state-modifying commands separately
				if cmd == "/handoff" {
					// Switch to Coder mode and pass context
					if m.currentMode == "architect" {
						m.currentMode = "coder"
						// Pass the last plan as context
						plan := m.currentResponse
						if plan == "" {
							m.messages = append(m.messages, lipgloss.NewStyle().Foreground(errorColor).Render("No plan to handoff. Generate a plan first."))
						} else {
							m.messages = append(m.messages, lipgloss.NewStyle().Foreground(secondaryColor).Render("Switched to Coder Mode. Handing off plan..."))
							// Trigger AI with the plan
							prompt := fmt.Sprintf("Here is the implementation plan. Please write the code for it:\n\n%s", plan)
							m.loading = true
							m.currentResponse = ""
							// Clear textarea
							m.textarea.Reset()
							return m, tea.Batch(tiCmd, vpCmd, spCmd, m.callAI(prompt))
						}
					} else {
						m.messages = append(m.messages, lipgloss.NewStyle().Foreground(errorColor).Render("Already in Coder mode."))
					}
					m.textarea.Reset()
					m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
					m.viewport.GotoBottom()
					return m, nil
				}

				// Handle other commands via ExecuteCommand
				output, err := ExecuteCommand(val, m.currentResponse, m.currentMode)
				if err != nil {
					m.messages = append(m.messages, lipgloss.NewStyle().Foreground(errorColor).Render(fmt.Sprintf("Error: %v", err)))
				} else {
					m.messages = append(m.messages, lipgloss.NewStyle().Foreground(secondaryColor).Render(output))
				}
				m.textarea.Reset()
				m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
				m.viewport.GotoBottom()
				return m, nil
			}

			if val != "" {
				userMsg := m.textarea.Value()

				// Style and append
				styledUserMsg := lipgloss.JoinVertical(lipgloss.Left,
					senderNameStyle.Render("You"),
					userStyle.Render(userMsg),
				)

				m.messages = append(m.messages, styledUserMsg)
				m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
				m.textarea.Reset()
				m.viewport.GotoBottom()

				m.loading = true
				m.currentResponse = "" // Reset response buffer
				// Trigger AI
				return m, tea.Batch(tiCmd, vpCmd, spCmd, m.callAI(userMsg))
			}
		default:
			// Check for @ trigger
			val := m.textarea.Value()

			// Calculate cursor index
			lines := strings.Split(val, "\n")
			line := m.textarea.Line()
			col := m.textarea.LineInfo().CharOffset

			cursor := 0
			for i := 0; i < line && i < len(lines); i++ {
				cursor += len(lines[i]) + 1 // +1 for newline
			}
			cursor += col

			// Simple check: if we just typed @ or are in suggestion mode
			if strings.Contains(val, "@") {
				if cursor > len(val) {
					cursor = len(val)
				}
				lastAt := strings.LastIndex(val[:cursor], "@")
				if lastAt != -1 {
					m.suggestionMode = true
					m.filterText = val[lastAt+1 : cursor]

					// Filter suggestions
					m.filtered = []string{}
					for _, f := range m.suggestions {
						if strings.Contains(strings.ToLower(f), strings.ToLower(m.filterText)) {
							m.filtered = append(m.filtered, f)
						}
					}
					if m.selectedIndex >= len(m.filtered) {
						m.selectedIndex = 0
					}
				} else {
					m.suggestionMode = false
				}
			} else {
				m.suggestionMode = false
			}
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		headerHeight := 0
		footerHeight := 6 // Textarea (3) + Status Bar (1) + Padding (2)
		verticalMarginHeight := headerHeight + footerHeight

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-verticalMarginHeight)
			m.viewport.YPosition = headerHeight
			m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - verticalMarginHeight
		}
		m.textarea.SetWidth(msg.Width - 4) // Account for padding

	// Handle AI response (custom msg)
	case aiResponseMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
			if len(os.Getenv("DEBUG")) > 0 {
				log.Printf("AI Error: %v", msg.err)
			}
			// If there was a placeholder, replace it with the error. Otherwise, append.
			if len(m.messages) > 0 && m.messages[len(m.messages)-1] == "" {
				m.messages[len(m.messages)-1] = fmt.Sprintf("Error: %v", msg.err)
			} else {
				m.messages = append(m.messages, fmt.Sprintf("Error: %v", msg.err))
			}
		}
		m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
		m.viewport.GotoBottom()

	case StreamMsg:
		// If loading is true, this is the first chunk. Append new AI message.
		// If loading is false, we are streaming. Update the last message.

		isFirstChunk := m.loading
		m.loading = false

		// Check if content is an error message from the stream
		if strings.HasPrefix(msg.Content, "Error:") {
			// Render error distinctly
			errorStyle := lipgloss.NewStyle().Foreground(errorColor).Bold(true)
			styledError := lipgloss.JoinVertical(lipgloss.Left,
				senderNameStyle.Render("System"),
				errorStyle.Render(msg.Content),
			)
			m.messages = append(m.messages, styledError)
			m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
			m.viewport.GotoBottom()
			return m, nil // Stop streaming on error
		}

		m.currentResponse += msg.Content

		// Re-render the last message (or create new one)
		width := m.width - 6
		if width < 20 {
			width = 20
		}

		// Render markdown with glamour
		var renderedContent string

		// Recreate renderer with correct width if needed, or just use a new one with FIXED style
		// AutoStyle causes the escape code leak.
		r, _ := glamour.NewTermRenderer(
			glamour.WithStandardStyle("dark"),
			glamour.WithWordWrap(width),
		)
		out, err := r.Render(m.currentResponse)
		if err != nil {
			renderedContent = m.currentResponse // Fallback
		} else {
			renderedContent = out
		}

		// AI Message Container
		// We remove the solid background style (aiStyle) and just use the rendered markdown
		// But we still want a "AI" label.

		styledAIMsg := lipgloss.JoinVertical(lipgloss.Left,
			senderNameStyle.Render("AI"),
			lipgloss.NewStyle().Padding(0, 2).Render(renderedContent),
		)

		if isFirstChunk {
			m.messages = append(m.messages, styledAIMsg)
		} else {
			if len(m.messages) > 0 {
				m.messages[len(m.messages)-1] = styledAIMsg
			}
		}

		m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
		m.viewport.GotoBottom()

		if msg.Done {
			// Auto-save code blocks in Coder mode
			if m.currentMode == "coder" {
				codeBlocks := ParseCodeBlocks(m.currentResponse)
				if len(codeBlocks) > 0 {
					var savedFiles []string
					for filename, content := range codeBlocks {
						err := os.WriteFile(filename, []byte(content), 0644)
						if err != nil {
							m.messages = append(m.messages, lipgloss.NewStyle().Foreground(errorColor).Render(fmt.Sprintf("Failed to save %s: %v", filename, err)))
						} else {
							savedFiles = append(savedFiles, filename)
						}
					}
					if len(savedFiles) > 0 {
						successMsg := lipgloss.NewStyle().Foreground(secondaryColor).Render(fmt.Sprintf("✅ Auto-saved: %s", strings.Join(savedFiles, ", ")))
						m.messages = append(m.messages, successMsg)
						m.viewport.SetContent(strings.Join(m.messages, "\n\n"))
						m.viewport.GotoBottom()
					}
				}
			}
			return m, nil
		}
		return m, waitForStream(msg.Channel)
	}

	return m, tea.Batch(tiCmd, vpCmd, spCmd)
}

type StreamMsg struct {
	Content string
	Channel chan string
	Done    bool
}

func waitForStream(sub chan string) tea.Cmd {
	return func() tea.Msg {
		data, ok := <-sub
		if !ok {
			return StreamMsg{Done: true}
		}
		return StreamMsg{Content: data, Channel: sub}
	}
}

func (m *Model) callAI(input string) tea.Cmd {
	return func() tea.Msg {
		// Process input to find @mentions and inject file content
		processedInput := ProcessInputWithContext(input, os.ReadFile, os.Stat)

		// Add user message to conversation history
		m.conversationHistory = append(m.conversationHistory, ConversationMessage{
			Role:    "user",
			Content: processedInput,
		})

		ch := make(chan string)
		ctx := context.Background()

		go func() {
			defer close(ch)

			// Compact conversation history if too long
			// Keep only the most recent 20 messages (10 turns of user+assistant)
			const maxHistoryMessages = 20
			startIdx := 0
			if len(m.conversationHistory) > maxHistoryMessages {
				startIdx = len(m.conversationHistory) - maxHistoryMessages
			}
			recentHistory := m.conversationHistory[startIdx:]

			// Build single prompt string from history
			var promptBuilder strings.Builder

			// Add system message based on mode
			if m.currentMode == "architect" {
				promptBuilder.WriteString("System: You are a software architect. Analyze requests and provide detailed implementation plans.\n\n")
			} else {
				promptBuilder.WriteString(`System: You are an expert Go coder. Write code for the following request.

IMPORTANT: For each file you create, use this exact format:
` + "```" + `go:path/to/filename.go
// your code here
` + "```" + `

Example:
` + "```" + `go:main.go
package main
func main() {}
` + "```" + `
`)
			}

			// Add conversation history (compacted)
			for _, msg := range recentHistory {
				if msg.Role == "user" {
					promptBuilder.WriteString(fmt.Sprintf("User: %s\n\n", msg.Content))
				} else if msg.Role == "assistant" {
					promptBuilder.WriteString(fmt.Sprintf("Assistant: %s\n\n", msg.Content))
				}
			}

			// The final prompt is the accumulated history
			finalPrompt := promptBuilder.String()

			log.Printf("Calling AI in mode: %s", m.currentMode)
			log.Printf("Prompt: %s", finalPrompt) // Uncomment to see full prompt

			var err error
			var fullResponse string
			if m.currentMode == "architect" {
				fullResponse, err = m.chatUseCase.StreamArchitect(ctx, finalPrompt, func(s string) {
					log.Printf("Received chunk: %d bytes", len(s))
					ch <- s
				})
			} else {
				fullResponse, err = m.chatUseCase.StreamCoder(ctx, finalPrompt, func(s string) {
					log.Printf("Received chunk: %d bytes", len(s))
					ch <- s
				})
			}

			if err != nil {
				log.Printf("AI Error: %v", err)
			} else {
				log.Printf("AI Request Completed. Response length: %d", len(fullResponse))
			}

			// Add assistant response to history
			if err == nil && fullResponse != "" {
				m.conversationHistory = append(m.conversationHistory, ConversationMessage{
					Role:    "assistant",
					Content: fullResponse,
				})
			}

			if err != nil {
				ch <- fmt.Sprintf("Error: %v", err)
			}
		}()

		return StreamMsg{Channel: ch} // Initial message to start listening
	}
}

// View is now in view.go

type aiResponseMsg struct {
	content string
	err     error
}
