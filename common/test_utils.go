package common

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTempFile creates a temporary file with the specific content
//
// returns the path to the temporary file
// exits the process if it fails
func WriteTempFile(t *testing.T, content string) string {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "input.txt")
	err := os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	return tmpFile
}
