package util

import (
	"bytes"
	"os"
	"strconv"
	"strings"
)

// --- Grid ---

type Cell struct {
	Row, Col int
}

var Dirs4 = [4]Cell{
	{-1, 0}, // up
	{0, 1},  // right
	{1, 0},  // down
	{0, -1}, // left
}

func (c Cell) Add(d Cell) Cell {
	return Cell{Row: c.Row + d.Row, Col: c.Col + d.Col}
}

func InBounds(grid [][]byte, c Cell) bool {
	return c.Row >= 0 && c.Row < len(grid) && c.Col >= 0 && c.Col < len(grid[0])
}

// --- Parsing ---

func MustAtoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

// --- I/O ---

func readFile(path string) []byte {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return bytes.TrimSpace(bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")))
}

func ReadLine(path string) string {
	return string(readFile(path))
}

func ReadLines(path string) []string {
	return strings.Split(string(readFile(path)), "\n")
}

func ReadBlocks(path string) [][]string {
	var blocks [][]string
	var curr []string
	for _, line := range ReadLines(path) {
		line = strings.TrimSpace(line)
		if line == "" {
			if len(curr) > 0 {
				blocks = append(blocks, curr)
				curr = nil
			}
			continue
		}
		curr = append(curr, line)
	}
	if len(curr) > 0 {
		blocks = append(blocks, curr)
	}
	return blocks
}

func ReadNums(path string) []int {
	lines := ReadLines(path)
	nums := make([]int, len(lines))
	for i, line := range lines {
		nums[i] = MustAtoi(line)
	}
	return nums
}

func ReadGrid(path string) [][]byte {
	return bytes.Split(readFile(path), []byte("\n"))
}

func ReadGrids(path string) [][][]byte {
	blocks := bytes.Split(readFile(path), []byte("\n\n"))
	grids := make([][][]byte, 0, len(blocks))
	for _, block := range blocks {
		grids = append(grids, bytes.Split(bytes.TrimSpace(block), []byte("\n")))
	}
	return grids
}

func ReadTokens(path string) []string {
	tokens := strings.Fields(string(readFile(path)))
	for i, token := range tokens {
		token = strings.TrimPrefix(token, "[")
		tokens[i] = strings.TrimSuffix(token, "]")
	}
	return tokens
}
