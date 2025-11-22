package ui

import (
	"fmt"
	"os"
	"strings"
)

// ProcessInputWithContext takes the user input, scans for @mentions to read files,
// and checks for a context.md file. It returns the augmented input string.
// It accepts a fileReader function to allow mocking file system access in tests.
func ProcessInputWithContext(input string, readFile func(string) ([]byte, error), stat func(string) (os.FileInfo, error)) string {
	processedInput := input
	words := strings.Fields(input)
	var fileContexts strings.Builder

	for _, word := range words {
		if strings.HasPrefix(word, "@") {
			filename := strings.TrimPrefix(word, "@")
			content, err := readFile(filename)
			if err == nil {
				fileContexts.WriteString(fmt.Sprintf("\n\n--- File: %s ---\n%s\n--- End of File %s ---\n", filename, content, filename))
			} else {
				fileContexts.WriteString(fmt.Sprintf("\n\n(Note: Could not read file %s: %v)\n", filename, err))
			}
		}
	}

	// Auto-load context.md if it exists
	if _, err := stat("context.md"); err == nil {
		content, err := readFile("context.md")
		if err == nil {
			fileContexts.WriteString(fmt.Sprintf("\n\n--- Project Context (context.md) ---\n%s\n--- End of Context ---\n", content))
		}
	}

	if fileContexts.Len() > 0 {
		processedInput += "\n\nContext Files:" + fileContexts.String()
	}

	return processedInput
}
