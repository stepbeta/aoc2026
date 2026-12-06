package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"

	"github.com/stepbeta/aoc2026/common"
)

type ItemCount struct {
	Value string
	Count int
}

func main() {
	inputPath := "input.txt"
	if len(os.Args) > 1 {
		inputPath = os.Args[1]
	}
	items, err := readAndSortInput(inputPath)
	if err != nil {
		log.Fatalf("failed to read and sort input: %v", err)
	}

	topResult, err := getCandidatesResult(items, true)
	if err != nil {
		log.Fatalf("topResult -- failed to convert item: %v", err)
	}
	fmt.Println("topResult:", topResult)

	bottomResult, err := getCandidatesResult(items, false)
	if err != nil {
		log.Fatalf("bottomResult -- failed to convert item: %v", err)
	}
	fmt.Println("bottomResult:", bottomResult)

}

func readAndSortInput(inputPath string) ([]ItemCount, error) {
	lines, err := common.ReadLines(inputPath)
	if err != nil {
		return nil, err
	}
	fmt.Printf("Day 01 -- Input -- loaded %d lines successfully!\n", len(lines))

	linesMap := make(map[string]int)
	for _, l := range lines {
		linesMap[l]++
	}
	items := make([]ItemCount, 0, len(linesMap))
	for k, v := range linesMap {
		items = append(items, ItemCount{Value: k, Count: v})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})
	return items, nil
}

func getCandidatesResult(items []ItemCount, top bool) (int, error) {
	var freq []ItemCount
	label := "bottom"
	if top {
		freq = items[:3]
		label = "top"
	} else {
		freq = items[len(items)-3:]
	}
	fmt.Printf("[%s] Chosen frequent items: %v\n", label, freq)
	result := 1
	for _, item := range freq {
		i, err := strconv.Atoi(item.Value)
		if err != nil {
			return 0, err
		}
		result *= i
	}
	return result, nil
}
