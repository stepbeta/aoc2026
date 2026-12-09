package main

import (
	"testing"

	"github.com/stepbeta/aoc2026/common"
)

const example = "57\n57\n55\n57\n76\n78\n57\n45\n43\n78\n43\n76\n43\n78\n57\n45\n57\n76\n43\n43\n76"

func TestCandidatesResult(t *testing.T) {
	tests := []struct {
		name        string
		fileContent string
		top         bool
		want        int
		expectError bool
	}{
		{
			name:        "example 1 top should give 186276",
			fileContent: example,
			top:         true,
			want:        186276,
			expectError: false,
		},
		{
			name:        "example 1 bottom should give 193050",
			fileContent: example,
			top:         false,
			want:        193050,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := common.WriteTempFile(t, tt.fileContent)
			items, _ := readAndSortInput(f)
			got, err := getCandidatesResult(items, tt.top)
			if (err != nil) != tt.expectError {
				t.Fatalf("getCandidatesResult() error = %v, expectError %v", err, tt.expectError)
			}
			if got != tt.want {
				t.Errorf("getCandidatesResult() got = %v, want %v", got, tt.want)
			}
		})
	}
}
