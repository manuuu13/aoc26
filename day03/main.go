package main

import (
	"aoc26/util"
	"fmt"
)

type cell = util.Cell

func main() {
	grid := util.ReadGrid("day03/input.txt")

	fmt.Println("result part 1:", solvePart1(grid))
	fmt.Println("result part 2:", solvePart2(grid))
}

func solvePart1(grid [][]byte) int {
	rows, cols := len(grid), len(grid[0])
	count := 0

	for row := range rows {
		for col := range cols {
			if grid[row][col] != '#' {
				continue
			}
			for d := 1; row+d < rows && col+d < cols; d++ {
				if grid[row+d][col] == '#' && grid[row][col+d] == '#' && grid[row+d][col+d] == '#' {
					count++
				}
			}
		}
	}

	return count
}

func solvePart2(grid [][]byte) int {
	rows, cols := len(grid), len(grid[0])
	count := 0

	var hashes []cell
	hasHash := make(map[cell]bool)

	for row := range rows {
		for col := range cols {
			if grid[row][col] == '#' {
				hash := cell{Row: row, Col: col}
				hashes = append(hashes, hash)
				hasHash[hash] = true
			}
		}
	}

	checkSquareSide := func(a, b, perp cell) {
		if hasHash[a.Add(perp)] && hasHash[b.Add(perp)] {
			count++
		}
	}

	for i := range len(hashes) {
		for j := i + 1; j < len(hashes); j++ {
			a, b := hashes[i], hashes[j]
			dr := b.Row - a.Row
			dc := b.Col - a.Col

			checkSquareSide(a, b, cell{Row: dc, Col: -dr})
			checkSquareSide(a, b, cell{Row: -dc, Col: dr})
		}
	}

	return count / 4
}
