package main

import (
	"aoc26/util"
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	nums := util.ReadNums("day01/input.txt")
	keys := keysByFreqDesc(nums)

	fmt.Println("result part 1:", solvePart1(keys))
	fmt.Println("result part 2:", solvePart2(keys))
}

func keysByFreqDesc(nums []int) []int {
	freq := make(map[int]int)
	for _, num := range nums {
		freq[num]++
	}

	keys := slices.Collect(maps.Keys(freq))

	slices.SortFunc(keys, func(a, b int) int {
		if freq[a] != freq[b] {
			return cmp.Compare(freq[b], freq[a])
		}
		return cmp.Compare(a, b)
	})

	return keys
}

func solvePart1(keys []int) int {
	res := 1
	n := len(keys)
	for i := 0; i < 3 && i < n; i++ {
		res *= keys[i]
	}

	return res
}

func solvePart2(keys []int) int {
	res := 1
	n := len(keys)
	for i := 0; i < 3 && i < n; i++ {
		res *= keys[n-1-i]
	}

	return res
}
