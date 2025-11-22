//go:build integration
// +build integration

package ai

import (
	"context"
	"testing"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"
)

// TestOllamaCloudConnection verifies connectivity to the real Ollama instance
// and the ability to generate text using the cloud model.
// This test is only run when the 'integration' build tag is provided.
func TestOllamaCloudConnection(t *testing.T) {
	ctx := context.Background()

	// Initialize Ollama plugin
	// Assuming default local address
	serverAddress := "http://127.0.0.1:11434"
	ollamaPlugin := &ollama.Ollama{
		ServerAddress: serverAddress,
	}

	// Init Genkit
	g := genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

	// Define Model
	// We use the Architect model (minimax-m2:cloud) for this test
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

	t.Logf("Connecting to Ollama at %s with model %s", serverAddress, modelName)

	// Test Generation
	t.Run("RealCloudGeneration", func(t *testing.T) {
		prompt := "Hello, this is a connectivity test. Please reply with 'OK'."
		req := ai.NewModelRequest(
			&ai.GenerationCommonConfig{Temperature: 0.1},
			ai.NewUserTextMessage(prompt),
		)

		t.Logf("Sending prompt: %q", prompt)
		start := time.Now()

		// We use a timeout to ensure the test doesn't hang forever
		ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()

		resp, err := model.Generate(ctx, req, nil)
		duration := time.Since(start)

		if err != nil {
			t.Fatalf("Real cloud generation failed: %v", err)
		}

		t.Logf("Response received in %v", duration)
		t.Logf("Response Text: %q", resp.Text())

		if resp.Text() == "" {
			t.Error("Response text is empty")
		}
	})
}
