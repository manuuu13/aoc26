package main

import (
	"aoc26/util"
	"container/heap"
	"fmt"
	"math"
	"strings"
)

type cell = util.Cell

type side int

const (
	north side = iota
	east
	south
	west
)

type room struct {
	id      byte
	layout  [][]byte
	mundane [][]byte
}

type doorDist [4][4]int

type node struct {
	pos  cell
	side side
}

type pqItem struct {
	n    node
	dist int
}

type priorityQueue []pqItem

func (pq priorityQueue) Len() int           { return len(pq) }
func (pq priorityQueue) Less(i, j int) bool { return pq[i].dist < pq[j].dist }
func (pq priorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }
func (pq *priorityQueue) Push(x any)        { *pq = append(*pq, x.(pqItem)) }
func (pq *priorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func main() {
	rooms := parseRooms("day12/input.txt")
	fmt.Println("result part 1:", solvePart1(rooms, 'T', 8))
}

func parseRooms(path string) map[byte]room {
	blocks := util.ReadBlocks(path)
	rooms := make(map[byte]room, len(blocks)/3)

	for i := 0; i < len(blocks); i += 3 {
		header := blocks[i][0]
		id := header[strings.IndexByte(header, '"')+1]
		rooms[id] = room{
			id:      id,
			layout:  toGrid(blocks[i+1]),
			mundane: toGrid(blocks[i+2]),
		}
	}

	return rooms
}

func toGrid(lines []string) [][]byte {
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}
	return grid
}

func doorCells(n int) [4]cell {
	mid := n / 2
	return [4]cell{
		north: {Row: 0, Col: mid},
		east:  {Row: mid, Col: n - 1},
		south: {Row: n - 1, Col: mid},
		west:  {Row: mid, Col: 0},
	}
}

func bfs(grid [][]byte, start cell) map[cell]int {
	dist := map[cell]int{start: 0}
	queue := []cell{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, d := range util.Dirs4 {
			next := curr.Add(d)
			if !util.InBounds(grid, next) || grid[next.Row][next.Col] == '#' {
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

func baseDoorDists(r room) doorDist {
	doors := doorCells(len(r.mundane))
	var res doorDist
	for from := range 4 {
		dist := bfs(r.mundane, doors[from])
		for to := range 4 {
			if d, ok := dist[doors[to]]; ok {
				res[from][to] = d
			} else {
				res[from][to] = math.MaxInt
			}
		}
	}
	return res
}

func opposite(s side) side {
	return (s + 2) % 4
}

func dijkstra(r room, subDists map[byte]doorDist, start node) map[node]int {
	dist := map[node]int{start: 0}
	pq := &priorityQueue{{n: start, dist: 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(pqItem)
		if curr.dist > dist[curr.n] {
			continue
		}

		subID := r.layout[curr.n.pos.Row][curr.n.pos.Col]
		sub := subDists[subID]
		for nextSide := range 4 {
			w := sub[curr.n.side][nextSide]
			if w == math.MaxInt || side(nextSide) == curr.n.side {
				continue
			}

			next := node{pos: curr.n.pos, side: side(nextSide)}
			nextDist := curr.dist + w
			if old, seen := dist[next]; !seen || nextDist < old {
				dist[next] = nextDist
				heap.Push(pq, pqItem{n: next, dist: nextDist})
			}
		}

		nextPos := curr.n.pos.Add(util.Dirs4[curr.n.side])
		if util.InBounds(r.layout, nextPos) {
			next := node{pos: nextPos, side: opposite(curr.n.side)}
			nextDist := curr.dist + 1
			if old, seen := dist[next]; !seen || nextDist < old {
				dist[next] = nextDist
				heap.Push(pq, pqItem{n: next, dist: nextDist})
			}
		}
	}

	return dist
}

func expandDoorDists(r room, subDists map[byte]doorDist) doorDist {
	doors := doorCells(len(r.layout))
	var res doorDist
	for from := range 4 {
		start := node{pos: doors[from], side: side(from)}
		dist := dijkstra(r, subDists, start)
		for to := range 4 {
			target := node{pos: doors[to], side: side(to)}
			if d, ok := dist[target]; ok {
				res[from][to] = d
			} else {
				res[from][to] = math.MaxInt
			}
		}
	}
	return res
}

func solvePart1(rooms map[byte]room, startID byte, expansions int) int {
	dists := make(map[byte]doorDist, len(rooms))
	for id, r := range rooms {
		dists[id] = baseDoorDists(r)
	}

	for range expansions + 1 {
		next := make(map[byte]doorDist, len(rooms))
		for id, r := range rooms {
			next[id] = expandDoorDists(r, dists)
		}
		dists = next
	}

	return dists[startID][west][east]
}
