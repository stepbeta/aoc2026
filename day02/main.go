package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/stepbeta/aoc2026/common"
)

var (
	inputPath = "input.txt"
	// red (r)
	// orange (o)
	// yellow (y)
	// green (g)
	// blue (b)
	// violet (v)
	pattern       = []string{"r", "o", "y", "g", "b", "v"}
	rankedPattern = []string{"o", "y", "g", "b", "v", "r"}
)

func main() {
	if len(os.Args) > 1 {
		inputPath = os.Args[1]
	}
	lines, err := common.ReadLines(inputPath)
	if err != nil || len(lines) != 1 {
		log.Fatalf("failed to read input: %v", err)
	}
	program := lines[0]
	fmt.Printf("Day 02 -- Input -- loaded %d-steps program successfully!\n", len(program))
	totalDistance, err := computeDistance(program)
	if err != nil {
		log.Fatalf("failed to compute distance: %v", err)
	}
	fmt.Printf("Day 02 -- Output -- total distance: %d\n", totalDistance)

	rearrangedProgram := rearrangeProgram(program)
	newDistance, err := computeDistance(rearrangedProgram)
	if err != nil {
		log.Fatalf("failed to compute distance: %v", err)
	}
	fmt.Printf("Day 02 -- Output -- new distance: %d\n", newDistance)
}

func computeDistance(program string) (int, error) {
	totalDistance := 0
	current := 'r' // program always starts at red waypoint
	for _, next := range program {
		d, err := stepDistance(string(current), string(next))
		if err != nil {
			return 0, err
		}
		totalDistance += d
		current = next
	}
	return totalDistance, nil
}

func stepDistance(current, next string) (int, error) {
	cIdx := slices.Index(pattern, current)
	nIdx := slices.Index(pattern, next)
	if cIdx == -1 || nIdx == -1 {
		return 0, fmt.Errorf("invalid color: %s or %s", current, next)
	}
	if cIdx < nIdx {
		return nIdx - cIdx, nil
	}
	return (6 + nIdx) - cIdx, nil
}

func rearrangeProgram(program string) string {
	rankedPattern = []string{"o", "y", "g", "b", "v", "r"}
	programSteps := strings.Split(program, "")
	slices.SortFunc(programSteps, func(a, b string) int {
		aIdx := slices.Index(rankedPattern, a)
		bIdx := slices.Index(rankedPattern, b)
		return bIdx - aIdx
	})
	newProg := strings.Join(programSteps, "")
	return newProg
}
