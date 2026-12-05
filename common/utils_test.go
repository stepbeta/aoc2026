package common

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadLines(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		content     string
		want        []string
		expectError bool
	}{
		{
			name:        "standard multi-line file",
			content:     "line one\nline two\nline three",
			want:        []string{"line one", "line two", "line three"},
			expectError: false,
		},
		{
			name:        "single line without newline",
			content:     "hello go",
			want:        []string{"hello go"},
			expectError: false,
		},
		{
			name:        "empty file",
			content:     "",
			want:        nil,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a temporary file for this specific test case
			tmpDir := t.TempDir()
			tmpFile := filepath.Join(tmpDir, "input.txt")
			err := os.WriteFile(tmpFile, []byte(tt.content), 0644)
			if err != nil {
				t.Fatalf("failed to create temp file: %v", err)
			}

			// Run the function under test
			got, err := ReadLines(tmpFile)

			// Check error expectations
			if (err != nil) != tt.expectError {
				t.Fatalf("ReadLines() error = %v, expectError %v", err, tt.expectError)
			}

			// Check slice content expectations
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReadLines() got = %v, want %v", got, tt.want)
			}
		})
	}

	// 3. Test an error case separately (like a non-existent file)
	t.Run("file does not exist", func(t *testing.T) {
		_, err := ReadLines("nonexistent_path_xyz.txt")
		if err == nil {
			t.Error("expected error for non-existent file, got nil")
		}
	})
}