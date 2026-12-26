package main

import (
	"aoc26/util"
	"cmp"
	"fmt"
	"slices"
	"strings"
)

const (
	pattern    = "roygbv"
	patternLen = len(pattern)
)

func main() {
	line := util.ReadLine("day02/input.txt")

	fmt.Println("result part 1:", solvePart1(line))
	fmt.Println("result part 2:", solvePart2(line))
}

func colorIndex(char rune) int {
	index := strings.IndexRune(pattern, char)
	if index == -1 {
		panic(fmt.Sprintf("unrecognized char: %q", char))
	}
	return index
}

func sortInput(input string) string {
	runes := []rune(input)
	slices.SortFunc(runes, func(a, b rune) int {
		indexA, indexB := colorIndex(a), colorIndex(b)
		if indexA == 0 {
			indexA = patternLen
		}
		if indexB == 0 {
			indexB = patternLen
		}
		return cmp.Compare(indexB, indexA)
	})
	return string(runes)
}

func solvePart1(input string) int {
	curr := 0
	dist := 0

	for _, char := range input {
		next := colorIndex(char)
		step := next - curr
		if step <= 0 {
			step += patternLen
		}
		dist += step
		curr = next
	}

	return dist
}

func solvePart2(input string) int {
	return solvePart1(sortInput(input))
}
