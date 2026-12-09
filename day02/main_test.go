package main

import (
	"testing"
)

func TestStepDistance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		current     string
		next        string
		want        int
		expectError bool
	}{
		{
			name:        "reject wrong 'next' letter",
			current:     "r",
			next:        "a",
			want:        0,
			expectError: true,
		},
		{
			name:        "reject wrong 'current' letter",
			current:     "z",
			next:        "r",
			want:        0,
			expectError: true,
		},
		{
			name:        "reject both wrong letters",
			current:     "z",
			next:        "a",
			want:        0,
			expectError: true,
		},
		{
			name:        "same letter should be 6",
			current:     "r",
			next:        "r",
			want:        6,
			expectError: false,
		},
		{
			name:        "red->orange is 1 step",
			current:     "r",
			next:        "o",
			want:        1,
			expectError: false,
		},
		{
			name:        "violet->red is 1 step",
			current:     "v",
			next:        "r",
			want:        1,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := stepDistance(tt.current, tt.next)
			if (err != nil) != tt.expectError {
				t.Fatalf("stepDistance() error = %v, expectError %v", err, tt.expectError)
			}
			if got != tt.want {
				t.Errorf("stepDistance() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestComputeDistance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		program     string
		want        int
		expectError bool
	}{
		{
			name:        "reject program with wrong letter in it",
			program:     "rab",
			want:        0,
			expectError: true,
		},
		{
			name:        "simple sequence program should be 6",
			program:     "oygbvr",
			want:        6,
			expectError: false,
		},
		{
			name:        "example program 1 should be 6",
			program:     "obbvb",
			want:        16,
			expectError: false,
		},
		{
			name:        "example program 2 should be 11",
			program:     "roygbv",
			want:        11,
			expectError: false,
		},
		{
			name:        "example program 3 should be 30",
			program:     "vbgyor",
			want:        30,
			expectError: false,
		},
		{
			name:        "example program 4 should be 35",
			program:     "vvvvvv",
			want:        35,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := computeDistance(tt.program)
			if (err != nil) != tt.expectError {
				t.Fatalf("computeDistance() error = %v, expectError %v", err, tt.expectError)
			}
			if got != tt.want {
				t.Errorf("computeDistance() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRearrangeProgramWithDistance(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		program      string
		want         string
		wantDistance int
	}{
		{
			name:         "example program 1",
			program:      "rybryb",
			want:         "rrbbyy",
			wantDistance: 32,
		},
		{
			name:         "example program 2",
			program:      "vrvbvg",
			want:         "rvvvbg",
			wantDistance: 33,
		},
		{
			name:         "example program 3",
			program:      "groovyyoyo",
			want:         "rvgyyyoooo",
			wantDistance: 55,
		},
		{
			name:         "example program 4",
			program:      "roygbvroygbvroygbv",
			want:         "rrrvvvbbbgggyyyooo",
			wantDistance: 103,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := rearrangeProgram(tt.program)
			if got != tt.want {
				t.Errorf("rearrangeProgram() got = %v, want %v", got, tt.want)
			}
			gotD, _ := computeDistance(got)
			if gotD != tt.wantDistance {
				t.Errorf("computeDistance(rearrangedProgram) got = %v, want %v", gotD, tt.wantDistance)
			}

		})
	}
}
