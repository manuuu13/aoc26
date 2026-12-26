package main

import (
	"aoc26/util"
	"container/heap"
	"fmt"
)

type cell = util.Cell

type state [16]cell

type pqItem struct {
	s state
	g int
	f int
}

type priorityQueue []pqItem

func (pq priorityQueue) Len() int { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool {
	if pq[i].f == pq[j].f {
		return pq[i].g > pq[j].g
	}
	return pq[i].f < pq[j].f
}
func (pq priorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }
func (pq *priorityQueue) Push(x any) { *pq = append(*pq, x.(pqItem)) }
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func main() {
	grids := util.ReadGrids("day10/input.txt")

	fmt.Println("result part 1:", solvePart1(grids))
	fmt.Println("result part 2:", solvePart2(grids))
}

func bfs(grid [][]byte, starts []cell) map[cell]int {
	dist := make(map[cell]int, len(starts))
	for _, s := range starts {
		dist[s] = 0
	}
	queue := append([]cell(nil), starts...)

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range util.Dirs4 {
			next := curr.Add(d)
			if grid[next.Row][next.Col] == '#' {
				continue
			}
			if _, seen := dist[next]; !seen {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}

	return dist
}

func heuristic(s state, n int, dist map[cell]int) int {
	maxDist := 0
	for i := range n {
		if dist[s[i]] > maxDist {
			maxDist = dist[s[i]]
		}
	}
	return maxDist
}

func move(grid [][]byte, s state, n int, d cell) state {
	for i := range n {
		curr := s[i]
		next := curr.Add(d)
		if grid[next.Row][next.Col] != '#' {
			s[i] = next
		}
	}
	return s
}

func astar(grid [][]byte, start state, n int, dist map[cell]int) int {
	pq := &priorityQueue{}
	heap.Init(pq)
	heap.Push(pq, pqItem{s: start, g: 0, f: heuristic(start, n, dist)})
	bestG := map[state]int{start: 0}

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(pqItem)
		if curr.g > bestG[curr.s] {
			continue
		}
		if curr.f == curr.g {
			return curr.g
		}
		for _, d := range util.Dirs4 {
			next := move(grid, curr.s, n, d)
			nextG := curr.g + 1
			if oldG, seen := bestG[next]; !seen || nextG < oldG {
				bestG[next] = nextG
				heap.Push(pq, pqItem{s: next, g: nextG, f: nextG + heuristic(next, n, dist)})
			}
		}
	}

	return -1
}

func parseGrid(grid [][]byte) (robots, shelters []cell) {
	for row := range grid {
		for col := range grid[row] {
			switch grid[row][col] {
			case '@':
				robots = append(robots, cell{Row: row, Col: col})
			case 'S':
				shelters = append(shelters, cell{Row: row, Col: col})
			}
		}
	}

	return robots, shelters
}

func solvePart1(grids [][][]byte) int {
	res := 1

	for _, grid := range grids {
		sum := 0
		robots, shelters := parseGrid(grid)

		dist := bfs(grid, robots)
		for _, shelter := range shelters {
			sum += dist[shelter]
		}
		res *= sum
	}

	return res
}

func solvePart2(grids [][][]byte) int {
	res := 1

	for _, grid := range grids {
		robots, shelters := parseGrid(grid)
		var start state

		dist := bfs(grid, shelters)
		copy(start[:], robots)
		res *= astar(grid, start, len(robots), dist)
	}

	return res
}
