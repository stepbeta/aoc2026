package main

import (
	"testing"

	"github.com/stepbeta/aoc2026/common"
)

func TestCountTreeSquares(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		treeMapContent string
		want           int
	}{
		{
			name:           "example map 1 - 1 square",
			treeMapContent: "#...#\n.....\n.....\n.....\n#...#",
			want:           1,
		},
		{
			name:           "example map 2 - 1 square",
			treeMapContent: ".#..#\n.....\n.....\n.#..#\n.....",
			want:           1,
		},
		{
			name:           "example map 3 - 1 square",
			treeMapContent: ".....\n.....\n.##..\n.##..\n.....",
			want:           1,
		},
		{
			name:           "example map 4 - 1 square",
			treeMapContent: "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			want:           1,
		},
		{
			name:           "example map 5 - 2 squares",
			treeMapContent: "#..#\n.##.\n.##.\n#..#",
			want:           2,
		},
		{
			name:           "example map 6 - 2 squares",
			treeMapContent: "#...#\n.....\n..#.#\n.....\n#.#.#",
			want:           2,
		},
		{
			name:           "example map 7 - 2 squares",
			treeMapContent: "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#",
			want:           2,
		},
		{
			name:           "example map 8 - 2 squares",
			treeMapContent: ".##..\n.##.#\n.....\n#.##.\n..##.",
			want:           2,
		},
		{
			name:           "example map 9 - 5 squares",
			treeMapContent: "#.#.#\n.....\n#.#.#\n.....\n#.#.#",
			want:           5,
		},
		{
			name:           "example map 10 - 30 squares",
			treeMapContent: "#####\n#####\n#####\n#####\n#####",
			want:           30,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := common.WriteTempFile(t, tt.treeMapContent)
			grid, _ := loadMap(f)
			got := countTreeSquares(grid)
			if got != tt.want {
				t.Errorf("countTreeSquares() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCountRotatedTreeSquares(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		treeMapContent string
		want           int
	}{
		{
			name:           "example map 1 - 1 square",
			treeMapContent: ".#...\n....#\n.....\n#....\n...#.",
			want:           1,
		},
		{
			name:           "example map 2 - 1 square",
			treeMapContent: "..#..\n.....\n#...#\n.....\n..#..",
			want:           1,
		},
		{
			name:           "example map 3 - 1 square",
			treeMapContent: "....#..\n.......\n#......\n.......\n......#\n.......\n..#....",
			want:           1,
		},
		{
			name:           "example map 4 - 6 square",
			treeMapContent: "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
			want:           6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := common.WriteTempFile(t, tt.treeMapContent)
			grid, _ := loadMap(f)
			got := countRotatedTreeSquares(grid)
			if got != tt.want {
				t.Errorf("countRotatedTreeSquares() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCountTotalTreeSquares(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		treeMapContent string
		want           int
	}{
		{
			name:           "example map 1 - 6 squares",
			treeMapContent: "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
			want:           6,
		},
		{
			name:           "example map 2 - 5 square",
			treeMapContent: "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			want:           5,
		},
		{
			name:           "example map 3 - 196 square",
			treeMapContent: "#######\n#######\n#######\n#######\n#######\n#######\n#######",
			want:           196,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := common.WriteTempFile(t, tt.treeMapContent)
			grid, _ := loadMap(f)
			got := countTotalTreeSquares(grid)
			if got != tt.want {
				t.Errorf("countRotatedTreeSquares() got = %v, want %v", got, tt.want)
			}
		})
	}
}
