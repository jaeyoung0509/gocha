package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ExecuteCommand parses and executes a slash command.
// It returns the output message or an error.
// context provides necessary data for commands like /write (last AI response).
// mode indicates the current AI mode ("architect" or "coder").
func ExecuteCommand(input string, context string, mode string) (string, error) {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return "", fmt.Errorf("empty command")
	}
	cmd := parts[0]

	switch cmd {
	case "/read":
		if len(parts) < 2 {
			return "", fmt.Errorf("usage: /read <filename>")
		}
		filename := parts[1]
		content, err := os.ReadFile(filename)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("--- File: %s ---\n%s\n--- End of File ---", filename, content), nil

	case "/write":
		if mode == "architect" {
			return "", fmt.Errorf("command /write is not allowed in architect mode")
		}
		if len(parts) < 2 {
			return "", fmt.Errorf("usage: /write <filename>")
		}
		filename := parts[1]
		if context == "" {
			return "", fmt.Errorf("no content to write (last AI response is empty)")
		}
		err := os.WriteFile(filename, []byte(context), 0644)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Saved last response to %s", filename), nil

	case "/exec":
		if len(parts) < 2 {
			return "", fmt.Errorf("usage: /exec <command>")
		}
		// Join the rest of the parts to form the command
		// This is a simple implementation, might not handle quotes perfectly
		// But sufficient for basic commands
		commandStr := strings.Join(parts[1:], " ")

		// Use sh -c to execute command string
		cmd := exec.Command("sh", "-c", commandStr)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("command failed: %v\nOutput:\n%s", err, output)
		}
		return string(output), nil

	default:
		return "", fmt.Errorf("unknown command: %s", cmd)
	}
}
