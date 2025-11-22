# GoCha (Go Tea)

GoCha is a terminal-based AI coding assistant built with Go, Bubble Tea, and Genkit. It provides an interactive CLI interface for chatting with AI models (Architect and Coder) to help with software development tasks.

## Features

- **Interactive CLI**: Built with Bubble Tea for a rich terminal experience.
- **Dual AI Modes**:
    - **Architect Mode**: Uses Minimax M2 (via Ollama) for high-level planning and design.
    - **Coder Mode**: Uses Qwen3 Coder (via Ollama) for code generation.
- **Streaming Responses**: Real-time AI responses.
- **File Context**: Mention files with `@` to include them in the context.
- **Clean Architecture**: Structured for maintainability and scalability.

## Architecture

The project follows Clean Architecture principles:

- **Domain Layer** (`internal/domain`): Contains core entities and interfaces (e.g., `AIService`).
- **Use Case Layer** (`internal/usecase`): Contains business logic (e.g., `ChatUseCase`).
- **Interface Adapters** (`internal/ui`): Contains the Bubble Tea UI implementation.
- **Infrastructure Layer** (`internal/infrastructure`): Contains external implementations (e.g., Genkit/Ollama integration).

## Prerequisites

- Go 1.23+
- Ollama (running locally with `minimax-m2` and `qwen3-coder` models)

## Installation

1.  Clone the repository.
2.  Install dependencies:
    ```bash
    go mod download
    ```

## Usage

Run the application:

```bash
go run cmd/gotea/main.go
```

### Controls

- **Type**: Enter message.
- **Enter**: Send message.
- **@**: Trigger file suggestion.
- **Shift+Tab**: Switch between Architect and Coder modes.
- **Ctrl+C**: Quit.

## License

MIT
