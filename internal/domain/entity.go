package domain

// ConversationMessage represents a single message in the conversation history
type ConversationMessage struct {
	Role    string // "user" or "assistant"
	Content string
}
