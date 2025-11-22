package ai

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"
)

// TestGenkitIntegration is an integration test that requires a running Ollama instance.
// It attempts to generate text using the configured model.
func TestGenkitIntegration(t *testing.T) {
	// Check if Ollama is running
	resp, err := http.Get("http://127.0.0.1:11434/api/tags")
	if err != nil {
		t.Skip("Skipping integration test: Ollama not running")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	t.Logf("Available Models: %s", string(body))

	ctx := context.Background()

	// Initialize Ollama plugin
	ollamaPlugin := &ollama.Ollama{
		ServerAddress: "http://127.0.0.1:11434",
	}

	// Init Genkit
	g := genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

	// Define Model
	// Using the exact model name found in curl output
	modelName := "minimax-m2:cloud"
	model := ollamaPlugin.DefineModel(g,
		ollama.ModelDefinition{
			Name: modelName,
			Type: "chat",
		},
		&ai.ModelOptions{
			Label: "Integration Test Model",
		},
	)

	if model == nil {
		t.Fatal("Failed to define model")
	}

	t.Logf("Model defined: %s", modelName)

	// Test Non-Streaming Generation
	t.Run("Non-Streaming", func(t *testing.T) {
		req := ai.NewModelRequest(
			&ai.GenerationCommonConfig{Temperature: 0.7},
			ai.NewUserTextMessage("Hello, are you working?"),
		)

		t.Log("Sending non-streaming request...")
		start := time.Now()
		resp, err := model.Generate(ctx, req, nil)
		duration := time.Since(start)

		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}

		t.Logf("Response received in %v", duration)
		t.Logf("Response Text: %q", resp.Text())

		if resp.Message != nil {
			t.Logf("Message Content Parts: %d", len(resp.Message.Content))
			for i, part := range resp.Message.Content {
				t.Logf("Part %d: IsText=%v, Text=%q", i, part.IsText(), part.Text)
			}
		}

		if resp.Text() == "" {
			t.Error("Response text is empty")
		}
	})

	// Test Streaming Generation
	t.Run("Streaming", func(t *testing.T) {
		req := ai.NewModelRequest(
			&ai.GenerationCommonConfig{Temperature: 0.7},
			ai.NewUserTextMessage("Count to 5."),
		)

		t.Log("Sending streaming request...")
		var collectedText string

		cb := func(ctx context.Context, chunk *ai.ModelResponseChunk) error {
			text := chunk.Text()
			t.Logf("Received chunk: %q", text)
			collectedText += text
			return nil
		}

		start := time.Now()
		resp, err := model.Generate(ctx, req, cb)
		duration := time.Since(start)

		if err != nil {
			t.Fatalf("Generate failed: %v", err)
		}

		t.Logf("Stream finished in %v", duration)
		t.Logf("Full Response Text: %q", resp.Text())
		t.Logf("Collected Stream Text: %q", collectedText)

		if collectedText == "" && resp.Text() == "" {
			t.Error("Both collected stream and final response text are empty")
		}
	})
}
