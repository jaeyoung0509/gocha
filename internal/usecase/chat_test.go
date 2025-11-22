package usecase

import (
	"context"
	"errors"
	"testing"
)

// MockAIService is a mock implementation of domain.AIService
type MockAIService struct {
	StreamArchitectFunc func(ctx context.Context, input string, onChunk func(string)) (string, error)
	StreamCoderFunc     func(ctx context.Context, input string, onChunk func(string)) (string, error)
}

func (m *MockAIService) StreamArchitect(ctx context.Context, input string, onChunk func(string)) (string, error) {
	if m.StreamArchitectFunc != nil {
		return m.StreamArchitectFunc(ctx, input, onChunk)
	}
	return "", nil
}

func (m *MockAIService) StreamCoder(ctx context.Context, input string, onChunk func(string)) (string, error) {
	if m.StreamCoderFunc != nil {
		return m.StreamCoderFunc(ctx, input, onChunk)
	}
	return "", nil
}

func TestChatUseCase_StreamArchitect(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		expectedResponse := "Architect response"
		mockService := &MockAIService{
			StreamArchitectFunc: func(ctx context.Context, input string, onChunk func(string)) (string, error) {
				onChunk(expectedResponse)
				return expectedResponse, nil
			},
		}
		uc := NewChatUseCase(mockService)

		var collectedChunks string
		resp, err := uc.StreamArchitect(context.Background(), "test input", func(chunk string) {
			collectedChunks += chunk
		})

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if resp != expectedResponse {
			t.Errorf("Expected response %q, got %q", expectedResponse, resp)
		}
		if collectedChunks != expectedResponse {
			t.Errorf("Expected collected chunks %q, got %q", expectedResponse, collectedChunks)
		}
	})

	t.Run("Error", func(t *testing.T) {
		expectedError := errors.New("architect error")
		mockService := &MockAIService{
			StreamArchitectFunc: func(ctx context.Context, input string, onChunk func(string)) (string, error) {
				return "", expectedError
			},
		}
		uc := NewChatUseCase(mockService)

		_, err := uc.StreamArchitect(context.Background(), "test input", func(chunk string) {})

		if err != expectedError {
			t.Errorf("Expected error %v, got %v", expectedError, err)
		}
	})
}

func TestChatUseCase_StreamCoder(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		expectedResponse := "Coder response"
		mockService := &MockAIService{
			StreamCoderFunc: func(ctx context.Context, input string, onChunk func(string)) (string, error) {
				onChunk(expectedResponse)
				return expectedResponse, nil
			},
		}
		uc := NewChatUseCase(mockService)

		var collectedChunks string
		resp, err := uc.StreamCoder(context.Background(), "test input", func(chunk string) {
			collectedChunks += chunk
		})

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if resp != expectedResponse {
			t.Errorf("Expected response %q, got %q", expectedResponse, resp)
		}
		if collectedChunks != expectedResponse {
			t.Errorf("Expected collected chunks %q, got %q", expectedResponse, collectedChunks)
		}
	})

	t.Run("Error", func(t *testing.T) {
		expectedError := errors.New("coder error")
		mockService := &MockAIService{
			StreamCoderFunc: func(ctx context.Context, input string, onChunk func(string)) (string, error) {
				return "", expectedError
			},
		}
		uc := NewChatUseCase(mockService)

		_, err := uc.StreamCoder(context.Background(), "test input", func(chunk string) {})

		if err != expectedError {
			t.Errorf("Expected error %v, got %v", expectedError, err)
		}
	})
}
