package ui

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestListFiles(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()

	// Create test files and directories
	// Structure:
	// tmpDir/
	//   file1.txt
	//   dir1/
	//     file2.go
	//   .hidden/
	//     secret.txt
	//   .hidden_file

	filesToCreate := []string{
		"file1.txt",
		"dir1/file2.go",
		".hidden/secret.txt",
		".hidden_file",
	}

	for _, p := range filesToCreate {
		fullPath := filepath.Join(tmpDir, p)
		err := os.MkdirAll(filepath.Dir(fullPath), 0755)
		if err != nil {
			t.Fatalf("Failed to create directory: %v", err)
		}
		err = os.WriteFile(fullPath, []byte("content"), 0644)
		if err != nil {
			t.Fatalf("Failed to create file: %v", err)
		}
	}

	// Run listFiles
	files, err := listFiles(tmpDir)
	if err != nil {
		t.Fatalf("listFiles failed: %v", err)
	}

	// Expected results (hidden files/dirs should be skipped)
	// Note: listFiles appends "/" to directories
	expected := []string{
		"file1.txt",
		"dir1/",
		"dir1/file2.go",
	}

	// Sort both for comparison
	sort.Strings(files)
	sort.Strings(expected)

	if len(files) != len(expected) {
		t.Errorf("Expected %d files, got %d", len(expected), len(files))
		t.Errorf("Expected: %v", expected)
		t.Errorf("Got: %v", files)
		return
	}

	for i := range files {
		if files[i] != expected[i] {
			t.Errorf("Mismatch at index %d: expected %s, got %s", i, expected[i], files[i])
		}
	}
}
