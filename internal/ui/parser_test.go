package ui

import (
	"testing"
)

func TestParseCodeBlocks(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]string
	}{
		{
			name:  "Single block with filename",
			input: "Here is the code:\n```go:main.go\npackage main\nfunc main() {}\n```",
			expected: map[string]string{
				"main.go": "package main\nfunc main() {}",
			},
		},
		{
			name:  "Multiple blocks",
			input: "File 1:\n```go:main.go\npackage main\n```\nFile 2:\n```go:utils.go\npackage utils\n```",
			expected: map[string]string{
				"main.go":  "package main",
				"utils.go": "package utils",
			},
		},
		{
			name:     "No filename",
			input:    "```go\npackage main\n```",
			expected: map[string]string{},
		},
		{
			name:  "Mixed content",
			input: "Text\n```go:foo.go\nfoo\n```\nMore text",
			expected: map[string]string{
				"foo.go": "foo",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCodeBlocks(tt.input)
			if len(got) != len(tt.expected) {
				t.Errorf("Expected %d blocks, got %d", len(tt.expected), len(got))
			}
			for file, content := range tt.expected {
				if got[file] != content {
					t.Errorf("For file %s, expected %q, got %q", file, content, got[file])
				}
			}
		})
	}
}
