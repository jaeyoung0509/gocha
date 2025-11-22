package usecase

import (
	"context"
	"gotea/internal/domain"
)

type ChatUseCase struct {
	aiService domain.AIService
}

func NewChatUseCase(aiService domain.AIService) *ChatUseCase {
	return &ChatUseCase{
		aiService: aiService,
	}
}

func (uc *ChatUseCase) StreamArchitect(ctx context.Context, input string, onChunk func(string)) (string, error) {
	return uc.aiService.StreamArchitect(ctx, input, onChunk)
}

func (uc *ChatUseCase) StreamCoder(ctx context.Context, input string, onChunk func(string)) (string, error) {
	return uc.aiService.StreamCoder(ctx, input, onChunk)
}
