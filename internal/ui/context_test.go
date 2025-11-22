package ui

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// MockFileInfo implements os.FileInfo for testing
type MockFileInfo struct{}

func (m MockFileInfo) Name() string       { return "context.md" }
func (m MockFileInfo) Size() int64        { return 100 }
func (m MockFileInfo) Mode() os.FileMode  { return 0644 }
func (m MockFileInfo) ModTime() time.Time { return time.Now() }
func (m MockFileInfo) IsDir() bool        { return false }
func (m MockFileInfo) Sys() interface{}   { return nil }

func TestProcessInputWithContext(t *testing.T) {
	mockFiles := map[string]string{
		"main.go":    "package main\nfunc main() {}",
		"context.md": "# Project Context",
	}

	mockReadFile := func(filename string) ([]byte, error) {
		if content, ok := mockFiles[filename]; ok {
			return []byte(content), nil
		}
		return nil, errors.New("file not found")
	}

	mockStat := func(filename string) (os.FileInfo, error) {
		if _, ok := mockFiles[filename]; ok {
			return MockFileInfo{}, nil
		}
		return nil, errors.New("file not found")
	}

	tests := []struct {
		name     string
		input    string
		expected []string // Substrings that should be present
	}{
		{
			name:  "Basic input without mentions",
			input: "Hello world",
			expected: []string{
				"Hello world",
				"--- Project Context (context.md) ---", // context.md is auto-loaded
			},
		},
		{
			name:  "Input with @main.go",
			input: "Refactor @main.go",
			expected: []string{
				"Refactor @main.go",
				"--- File: main.go ---",
				"package main",
				"--- Project Context (context.md) ---",
			},
		},
		{
			name:  "Input with non-existent file",
			input: "Check @missing.go",
			expected: []string{
				"Check @missing.go",
				"(Note: Could not read file missing.go:",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProcessInputWithContext(tt.input, mockReadFile, mockStat)
			for _, exp := range tt.expected {
				if !strings.Contains(result, exp) {
					t.Errorf("Expected result to contain %q, but it didn't.\nResult:\n%s", exp, result)
				}
			}
		})
	}
}
