package ai

import (
	"context"
	"fmt"
	"log"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"
)

type AIClient struct {
	Genkit         *genkit.Genkit
	ArchitectModel ai.Model
	CoderModel     ai.Model
}

// InitGenkit initializes the Genkit framework and Ollama plugin
func InitGenkit(ctx context.Context) (*AIClient, error) {
	// Initialize Ollama plugin configuration
	// The plugin will use the default local address http://127.0.0.1:11434
	ollamaPlugin := &ollama.Ollama{
		ServerAddress: "http://127.0.0.1:11434",
	}

	// Create Genkit instance
	g := genkit.Init(ctx, genkit.WithPlugins(ollamaPlugin))

	// Define models
	// Architect: Minimax M2 (Cloud)
	architectModel := ollamaPlugin.DefineModel(g,
		ollama.ModelDefinition{
			Name: "minimax-m2:cloud",
			Type: "chat",
		},
		&ai.ModelOptions{
			Label: "Architect Model",
		},
	)

	// Coder: Qwen3 Coder (Cloud)
	coderModel := ollamaPlugin.DefineModel(g,
		ollama.ModelDefinition{
			Name: "qwen3-coder:480b-cloud",
			Type: "chat",
		},
		&ai.ModelOptions{
			Label: "Coder Model",
		},
	)

	if architectModel == nil || coderModel == nil {
		return nil, fmt.Errorf("failed to define ollama models")
	}

	return &AIClient{
		Genkit:         g,
		ArchitectModel: architectModel,
		CoderModel:     coderModel,
	}, nil
}

// StreamArchitect runs the architect model with streaming
func (c *AIClient) StreamArchitect(ctx context.Context, input string, onChunk func(string)) (string, error) {
	// Simplify prompt to just the input string for debugging
	// Some models might have issues with complex message structures
	req := ai.NewModelRequest(
		&ai.GenerationCommonConfig{Temperature: 0.7},
		ai.NewUserTextMessage(input),
	)

	var streamed bool
	cb := func(ctx context.Context, chunk *ai.ModelResponseChunk) error {
		text := chunk.Text()
		if text != "" {
			streamed = true
			onChunk(text)
		}
		return nil
	}

	log.Println("StreamArchitect: Generating...")
	resp, err := c.ArchitectModel.Generate(ctx, req, cb)
	if err != nil {
		log.Printf("StreamArchitect Error: %v", err)
		return "", err
	}

	// Log detailed response for debugging
	log.Printf("StreamArchitect Response Text Length: %d", len(resp.Text()))
	if resp.Message != nil {
		log.Printf("StreamArchitect Message Content Parts: %d", len(resp.Message.Content))
		for i, part := range resp.Message.Content {
			log.Printf("Part %d: IsText=%v, Text=%q", i, part.IsText(), part.Text)
		}
	}

	// If no chunks were streamed, send the full response
	if !streamed {
		if resp.Text() != "" {
			log.Println("StreamArchitect: No chunks streamed, sending full response")
			onChunk(resp.Text())
		} else {
			err := fmt.Errorf("empty response from model (latency: %v). Check if model is installed and running", resp.LatencyMs)
			log.Printf("StreamArchitect Error: %v", err)
			return "", err
		}
	}

	return resp.Text(), nil
}

// StreamCoder runs the coder model with streaming
func (c *AIClient) StreamCoder(ctx context.Context, input string, onChunk func(string)) (string, error) {
	req := ai.NewModelRequest(
		&ai.GenerationCommonConfig{Temperature: 0.2},
		ai.NewUserTextMessage(input),
	)

	var streamed bool
	cb := func(ctx context.Context, chunk *ai.ModelResponseChunk) error {
		text := chunk.Text()
		if text != "" {
			streamed = true
			onChunk(text)
		}
		return nil
	}

	log.Println("StreamCoder: Generating...")
	resp, err := c.CoderModel.Generate(ctx, req, cb)
	if err != nil {
		log.Printf("StreamCoder Error: %v", err)
		return "", err
	}

	log.Printf("StreamCoder Response Text Length: %d", len(resp.Text()))
	if resp.Message != nil {
		log.Printf("StreamCoder Message Content Parts: %d", len(resp.Message.Content))
		for i, part := range resp.Message.Content {
			log.Printf("Part %d: IsText=%v, Text=%q", i, part.IsText(), part.Text)
		}
	}

	// If no chunks were streamed, send the full response
	if !streamed {
		if resp.Text() != "" {
			log.Println("StreamCoder: No chunks streamed, sending full response")
			onChunk(resp.Text())
		} else {
			err := fmt.Errorf("empty response from model (latency: %v). Check if model is installed and running", resp.LatencyMs)
			log.Printf("StreamCoder Error: %v", err)
			return "", err
		}
	}

	return resp.Text(), nil
}
