package ui

import (
	"regexp"
	"strings"
)

// ParseCodeBlocks extracts code blocks with filenames from the text.
// Format expected: ```lang:filename ... ```
func ParseCodeBlocks(text string) map[string]string {
	results := make(map[string]string)

	// Regex to match code blocks with filenames
	// Matches ```language:filename\ncontent```
	// Note: This is a simple regex, might need refinement for edge cases
	re := regexp.MustCompile("(?s)```[a-zA-Z0-9]*:([^\n]+)\n(.*?)```")

	matches := re.FindAllStringSubmatch(text, -1)
	for _, match := range matches {
		if len(match) == 3 {
			filename := strings.TrimSpace(match[1])
			content := strings.TrimSpace(match[2]) // Trim leading/trailing newlines from content
			results[filename] = content
		}
	}

	return results
}
