package main

import (
	"aoc26/util"
	"fmt"
	"math"
	"strings"
)

const eps = 1e-9

type point struct {
	x, y int
}

type equation struct {
	terms  map[string]float64
	rx, ry float64
}

func main() {
	lines := util.ReadLines("day07/input.txt")
	equations := parseLines(lines)

	fmt.Println("result part 1:", solvePart1(equations))
	fmt.Println("result part 2:", solvePart2(equations))
}

func mustParsePair(field string) (float64, float64) {
	xs, ys, ok := strings.Cut(field, ",")
	if !ok {
		panic(fmt.Errorf("expected x,y pair, got %q", field))
	}
	return float64(util.MustAtoi(xs)), float64(util.MustAtoi(ys))
}

func parseLines(lines []string) []equation {
	equations := make([]equation, 0, len(lines))

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[1] != "is" {
			panic(fmt.Errorf("invalid line %q", line))
		}

		switch {
		case len(fields) == 4 && fields[2] == "at":
			x, y := mustParsePair(fields[3])
			equations = append(equations, equation{
				terms: map[string]float64{fields[0]: 1},
				rx:    x,
				ry:    y,
			})
		case len(fields) == 6 && fields[2] == "between" && fields[4] == "and":
			equations = append(equations, equation{
				terms: map[string]float64{fields[0]: 2, fields[3]: -1, fields[5]: -1},
				rx:    0,
				ry:    0,
			})
		case len(fields) == 5 && fields[3] == "from":
			x, y := mustParsePair(fields[2])
			equations = append(equations, equation{
				terms: map[string]float64{fields[0]: 1, fields[4]: -1},
				rx:    x,
				ry:    y,
			})
		default:
			panic(fmt.Errorf("invalid line %q", line))
		}
	}

	return equations
}

func buildMatrix(equations []equation) ([][]float64, map[string]int) {
	colIndex := make(map[string]int)
	for _, eq := range equations {
		for name := range eq.terms {
			if _, exists := colIndex[name]; !exists {
				colIndex[name] = len(colIndex)
			}
		}
	}

	n := len(colIndex)
	mat := make([][]float64, len(equations))
	for i, eq := range equations {
		row := make([]float64, n+2)
		for name, coeff := range eq.terms {
			row[colIndex[name]] = coeff
		}
		row[n] = eq.rx
		row[n+1] = eq.ry
		mat[i] = row
	}

	return mat, colIndex
}

func findPivotRow(mat [][]float64, col, startRow int) int {
	bestRow := startRow
	for r := startRow + 1; r < len(mat); r++ {
		if math.Abs(mat[r][col]) > math.Abs(mat[bestRow][col]) {
			bestRow = r
		}
	}
	return bestRow
}

func reduceToRREF(mat [][]float64, numVars int) {
	pivotRow := 0
	numCols := numVars + 2

	for col := 0; col < numVars && pivotRow < len(mat); col++ {
		bestRow := findPivotRow(mat, col, pivotRow)
		if math.Abs(mat[bestRow][col]) < eps {
			continue
		}

		mat[pivotRow], mat[bestRow] = mat[bestRow], mat[pivotRow]

		pivot := mat[pivotRow][col]
		for c := col; c < numCols; c++ {
			mat[pivotRow][c] /= pivot
		}

		for r := range len(mat) {
			if r == pivotRow {
				continue
			}
			factor := mat[r][col]
			if math.Abs(factor) < eps {
				continue
			}
			for c := col; c < numCols; c++ {
				mat[r][c] -= factor * mat[pivotRow][c]
			}
		}

		pivotRow++
	}
}

func extractPoint(mat [][]float64, targetCol, numVars int) (point, bool) {
	for _, row := range mat {
		if math.Abs(row[targetCol]-1) >= eps {
			continue
		}

		unique := true
		for c := range numVars {
			if c != targetCol && math.Abs(row[c]) >= eps {
				unique = false
				break
			}
		}

		if unique {
			return point{
				x: int(math.Round(row[numVars])),
				y: int(math.Round(row[numVars+1])),
			}, true
		}
	}

	return point{}, false
}

func resolveEquations(equations []equation, target string) point {
	mat, colIndex := buildMatrix(equations)

	targetCol, ok := colIndex[target]
	if !ok {
		panic(fmt.Errorf("unknown target %q", target))
	}

	numVars := len(colIndex)
	reduceToRREF(mat, numVars)

	pt, ok := extractPoint(mat, targetCol, numVars)
	if !ok {
		panic(fmt.Errorf("target %q is not uniquely determined", target))
	}
	return pt
}

func solvePart1(equations []equation) point {
	return resolveEquations(equations, "SHOVEL")
}

func solvePart2(equations []equation) point {
	return resolveEquations(equations, "X")
}
