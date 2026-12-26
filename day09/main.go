package main

import (
	"aoc26/util"
	"fmt"
)

type cell = util.Cell

type direction int

const (
	up direction = iota
	right
	down
	left
)

type state int

const (
	unknown state = iota
	star
	hash
)

type neighbors [4]state

var pipeDirs = map[byte][2]direction{
	'|': {up, down},
	'-': {left, right},
	'F': {down, right},
	'7': {down, left},
	'L': {up, right},
	'J': {up, left},
}

var pipeCost = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func main() {
	grid := util.ReadGrid("day09/input.txt")

	fmt.Println("result part 1:", solvePart1(grid))
	fmt.Println("result part 2:", solvePart2(grid))
}

func opposite(dir direction) direction {
	return (dir + 2) % 4
}

func cloneGrid(grid [][]byte) [][]byte {
	res := make([][]byte, len(grid))
	for i, row := range grid {
		res[i] = append([]byte(nil), row...)
	}
	return res
}

func classifyNeighbor(grid [][]byte, c cell, dir direction) state {
	if !util.InBounds(grid, c) {
		return hash
	}

	ch := grid[c.Row][c.Col]
	if ch == '.' {
		return unknown
	}
	dirs, ok := pipeDirs[ch]
	if !ok {
		return hash
	}

	opp := opposite(dir)
	if dirs[0] == opp || dirs[1] == opp {
		return star
	}
	return hash
}

func walkChain(grid [][]byte, c cell, dir direction) (cell, int) {
	curr := c.Add(util.Dirs4[dir])
	from := opposite(dir)
	length := 2

	for {
		dirs, ok := pipeDirs[grid[curr.Row][curr.Col]]
		if !ok {
			return curr, length
		}
		next := dirs[0]
		if next == from {
			next = dirs[1]
		}
		curr = curr.Add(util.Dirs4[next])
		from = opposite(next)
		length++
	}
}

func mapNeighbors(grid [][]byte, c cell, totalPipes int) neighbors {
	var nbrs neighbors
	for dir, d := range util.Dirs4 {
		nbrs[dir] = classifyNeighbor(grid, c.Add(d), direction(dir))
	}

	if totalPipes > 0 {
		for dir, s := range nbrs {
			if s != star {
				continue
			}
			end, length := walkChain(grid, c, direction(dir))
			if length >= totalPipes {
				continue
			}
			for otherDir, d := range util.Dirs4 {
				if nbrs[otherDir] == unknown && c.Add(d) == end {
					nbrs[otherDir] = hash
				}
			}
		}
	}

	return nbrs
}

func pipeFor(a, b direction) byte {
	for ch, dirs := range pipeDirs {
		if (dirs[0] == a && dirs[1] == b) || (dirs[0] == b && dirs[1] == a) {
			return ch
		}
	}
	return '.'
}

func resolveCell(nbrs neighbors) (byte, bool) {
	var stars, open []direction
	for dir, c := range nbrs {
		if c == star {
			stars = append(stars, direction(dir))
		}
		if c != hash {
			open = append(open, direction(dir))
		}
	}

	if len(stars) == 2 {
		return pipeFor(stars[0], stars[1]), true
	}
	if len(open) == 2 {
		return pipeFor(open[0], open[1]), true
	}
	return '.', false
}

func getCost(ch byte, c cell) int {
	return pipeCost[ch] * (1 + c.Row + 1000*c.Col)
}

func fillGrid(grid [][]byte, avoidLoops bool) int {
	rows, cols := len(grid), len(grid[0])
	totalPipes := 0
	if avoidLoops {
		for row := range rows {
			for col := range cols {
				if grid[row][col] != '#' {
					totalPipes++
				}
			}
		}
	}

	changed := true
	for changed {
		changed = false
		for row := range rows {
			for col := range cols {
				if grid[row][col] != '.' {
					continue
				}

				nbrs := mapNeighbors(grid, cell{Row: row, Col: col}, totalPipes)
				if ch, ok := resolveCell(nbrs); ok {
					grid[row][col] = ch
					changed = true
				}
			}
		}
	}

	totalCost := 0
	for i := range rows {
		for j := range cols {
			if avoidLoops && grid[i][j] == '.' {
				panic(fmt.Errorf("unresolved cell at (%d, %d)", i, j))
			}
			totalCost += getCost(grid[i][j], cell{Row: i, Col: j})
		}
	}

	return totalCost
}

func solvePart1(grid [][]byte) int {
	return fillGrid(cloneGrid(grid), false)
}

func solvePart2(grid [][]byte) int {
	return fillGrid(cloneGrid(grid), true)
}
