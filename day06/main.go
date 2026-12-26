package main

import (
	"aoc26/util"
	"fmt"
	"math"
	"slices"
	"strings"
)

type coord struct {
	x, y int
}

func main() {
	lines := util.ReadLines("day06/input.txt")
	adj := mapToAdj(lines)

	fmt.Println("result part 1:", solvePart1(adj))
	fmt.Println("result part 2:", solvePart2(adj))
}

func parseLine(line string) (int, []int) {
	head, rest, ok := strings.Cut(line, "-")
	if !ok {
		panic(fmt.Errorf("missing '-' in %q", line))
	}

	node := util.MustAtoi(head)
	parts := strings.Split(rest, ",")
	edges := make([]int, len(parts))
	for i, part := range parts {
		edges[i] = util.MustAtoi(part)
	}

	return node, edges
}

func mapToAdj(lines []string) map[int][]int {
	adj := make(map[int][]int)
	addEdge := func(a, b int) {
		if !slices.Contains(adj[a], b) {
			adj[a] = append(adj[a], b)
		}
	}
	for _, line := range lines {
		node, edges := parseLine(line)
		for _, next := range edges {
			addEdge(node, next)
			addEdge(next, node)
		}
	}

	return adj
}

func bfsDistances(adj map[int][]int, start int) (map[int]int, int) {
	dist := map[int]int{start: 0}
	queue := []int{start}
	maxDist := 0

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		maxDist = dist[curr]

		for _, next := range adj[curr] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}

	return dist, maxDist
}

func solvePart1(adj map[int][]int) int {
	middleNode := 0
	minMaxDist := math.MaxInt

	for node := range adj {
		_, maxDist := bfsDistances(adj, node)
		if maxDist < minMaxDist || (maxDist == minMaxDist && node < middleNode) {
			minMaxDist = maxDist
			middleNode = node
		}
	}

	return middleNode
}

func orient(c coord, k int) coord {
	return [8]coord{
		{c.x, c.y}, {c.y, -c.x}, {-c.x, -c.y}, {-c.y, c.x},
		{c.x, -c.y}, {c.y, c.x}, {-c.x, c.y}, {-c.y, -c.x},
	}[k]
}

func solvePart2(adj map[int][]int) coord {
	n := int(math.Round(math.Sqrt(float64(len(adj)))))
	if n*n != len(adj) {
		panic("node count is not a square")
	}

	var corners []int
	for node, nbrs := range adj {
		if len(nbrs) == 2 {
			corners = append(corners, node)
		}
	}
	if len(corners) != 4 {
		panic(fmt.Errorf("expected 4 corners, got %d", len(corners)))
	}

	origin := corners[0]
	d0, _ := bfsDistances(adj, origin)

	side := -1
	for _, corner := range corners {
		if corner != origin && d0[corner] == n-1 {
			side = corner
			break
		}
	}
	if side < 0 {
		panic("could not find adjacent corner")
	}
	d1, _ := bfsDistances(adj, side)

	pins := map[int]coord{
		1: {x: 47, y: 30},
		2: {x: 29, y: 59},
		3: {x: 56, y: 35},
	}

	targets := []int{1, 2, 3, 2026}
	localCoords := make(map[int]coord, len(targets))
	for _, node := range targets {
		localCoords[node] = coord{
			x: (d0[node] + d1[node] - (n - 1)) / 2,
			y: (d0[node] - d1[node] + (n - 1)) / 2,
		}
	}

	for k := range 8 {
		p1 := orient(localCoords[1], k)
		dx, dy := pins[1].x-p1.x, pins[1].y-p1.y

		match := true
		for id, want := range pins {
			p := orient(localCoords[id], k)
			if p.x+dx != want.x || p.y+dy != want.y {
				match = false
				break
			}
		}

		if match {
			target := orient(localCoords[2026], k)
			return coord{x: target.x + dx, y: target.y + dy}
		}
	}

	panic("no orientation matches pins")
}
