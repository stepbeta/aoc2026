package main

import (
	"fmt"
	"log"
	"os"

	"github.com/stepbeta/aoc2026/common"
)

const (
	treeSymbol   rune = '#'
	groundSymbol rune = '.'
)

var (
	inputPath = "input.txt"
)

func main() {
	if len(os.Args) > 1 {
		inputPath = os.Args[1]
	}
	grid, err := loadMap(inputPath)
	if err != nil {
		log.Fatalf("failed to read input: %v", err)
	}
	squares := countTotalTreeSquares(grid)
	fmt.Println("Day03 -- Output -- Squares:", squares)
}

func loadMap(inputPath string) ([][]rune, error) {
	lines, err := common.ReadLines(inputPath)
	if err != nil {
		return nil, err
	}
	grid := make([][]rune, len(lines))
	for y, l := range lines {
		grid[y] = []rune(l)
	}

	return grid, nil
}

func countTotalTreeSquares(grid [][]rune) int {
	return countTreeSquares(grid) + countRotatedTreeSquares(grid)
}

func countTreeSquares(grid [][]rune) int {
	squares := 0
	for row := range len(grid) - 1 { // no point checking last row
		for col := range len(grid[row]) { // skip last column
			// (row, col) -> starting point
			for d := 1; d < min(len(grid[row])-col, len(grid)-row); d++ {
				// d = square edge
				topLeft := grid[row][col]
				bottomLeft := grid[row+d][col]
				topRight := grid[row][col+d]
				bottomRight := grid[row+d][col+d]
				if topLeft == treeSymbol &&
					bottomLeft == treeSymbol &&
					topRight == treeSymbol &&
					bottomRight == treeSymbol {
					squares++
				}
			}
		}
	}
	return squares
}

func countRotatedTreeSquares(grid [][]rune) int {
	rows := len(grid)
	cols := len(grid[0])

	inBounds := func(r, c int) bool {
		return r >= 0 && r < rows && c >= 0 && c < cols
	}

	squares := 0
	for row := range rows {
		for col := range cols {
			if grid[row][col] != treeSymbol {
				continue
			}
			for dr := 1; dr < rows; dr++ {
				for dc := 1; dc < cols; dc++ {
					r2, c2 := row+dr, col+dc
					r3, c3 := row+dr+dc, col+dc-dr
					r4, c4 := row+dc, col-dr

					if !inBounds(r2, c2) || !inBounds(r3, c3) || !inBounds(r4, c4) {
						continue
					}

					if grid[r2][c2] == treeSymbol &&
						grid[r3][c3] == treeSymbol &&
						grid[r4][c4] == treeSymbol {
						squares++
					}
				}
			}
		}
	}

	return squares
}
