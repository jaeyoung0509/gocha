package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"gotea/internal/infrastructure/ai"
	"gotea/internal/ui"
	"gotea/internal/usecase"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Always enable debug logging to file for troubleshooting
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()

	// Increase HTTP client timeout to prevent "context deadline exceeded"
	// Using very high timeout for long-running AI responses
	http.DefaultClient.Timeout = 30 * time.Minute
	os.Setenv("OLLAMA_TIMEOUT", "1800s") // 30 minutes

	// Initialize AI Client (Infrastructure)
	ctx := context.Background()
	aiClient, err := ai.InitGenkit(ctx)
	if err != nil {
		fmt.Printf("Failed to initialize AI client: %v\n", err)
		os.Exit(1)
	}

	// Initialize Use Case
	chatUseCase := usecase.NewChatUseCase(aiClient)

	p := tea.NewProgram(ui.InitialModel(chatUseCase))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
