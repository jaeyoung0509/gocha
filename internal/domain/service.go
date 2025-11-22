package domain

import "context"

// AIService defines the interface for AI model interactions
type AIService interface {
	StreamArchitect(ctx context.Context, input string, onChunk func(string)) (string, error)
	StreamCoder(ctx context.Context, input string, onChunk func(string)) (string, error)
}
