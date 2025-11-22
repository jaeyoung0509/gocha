package ui

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCommands tests the logic for various slash commands.
// Since commands are currently embedded in the Update loop, we might need to extract them
// or simulate the Model.Update behavior.
// For TDD, it's better to extract the command logic first.
// Let's assume we will extract command handling to a function `HandleCommand`.

func TestHandleCommand_Read(t *testing.T) {
	// Setup temp file
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test_read.txt")
	content := "Hello, World!"
	err := os.WriteFile(filename, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	// Mock dependencies if needed. For now, we just test the logic we plan to write.
	// We need a function that takes the command string and returns the result message.

	// This test expects a function Signature like:
	// func ExecuteCommand(input string, context string, mode string) (string, error)

	cmd := "/read " + filename
	// "architect" mode should allow read
	output, err := ExecuteCommand(cmd, "", "architect")

	if err != nil {
		t.Fatalf("ExecuteCommand failed: %v", err)
	}

	expected := "--- File: " + filename + " ---\n" + content + "\n--- End of File ---"
	if output != expected {
		t.Errorf("Expected output:\n%q\nGot:\n%q", expected, output)
	}
}

func TestHandleCommand_Read_NotFound(t *testing.T) {
	cmd := "/read non_existent_file.txt"
	_, err := ExecuteCommand(cmd, "", "architect")

	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}

func TestHandleCommand_Write(t *testing.T) {
	tmpDir := t.TempDir()
	filename := filepath.Join(tmpDir, "test_write.txt")
	content := "Generated Code"

	cmd := "/write " + filename
	// "coder" mode should allow write
	output, err := ExecuteCommand(cmd, content, "coder")

	if err != nil {
		t.Fatalf("ExecuteCommand failed: %v", err)
	}

	expected := "Saved last response to " + filename
	if output != expected {
		t.Errorf("Expected output: %q, got %q", expected, output)
	}

	// Verify file content
	savedContent, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read saved file: %v", err)
	}
	if string(savedContent) != content {
		t.Errorf("Saved content mismatch. Expected %q, got %q", content, string(savedContent))
	}
}

func TestHandleCommand_Write_Restricted(t *testing.T) {
	cmd := "/write test.txt"
	// "architect" mode should NOT allow write
	_, err := ExecuteCommand(cmd, "content", "architect")

	if err == nil {
		t.Error("Expected error for /write in architect mode, got nil")
	}
	expectedErr := "command /write is not allowed in architect mode"
	if err.Error() != expectedErr {
		t.Errorf("Expected error %q, got %q", expectedErr, err.Error())
	}
}

func TestHandleCommand_Exec(t *testing.T) {
	// Test echo command
	cmd := "/exec echo Hello"
	// "architect" mode should allow exec (as per user request: 1, 3 allowed)
	output, err := ExecuteCommand(cmd, "", "architect")

	if err != nil {
		t.Fatalf("ExecuteCommand failed: %v", err)
	}

	expected := "Hello\n" // echo adds a newline
	if output != expected {
		t.Errorf("Expected output: %q, got %q", expected, output)
	}
}
