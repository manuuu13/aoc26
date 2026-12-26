package main

import (
	"aoc26/util"
	"fmt"
	"math"
	"strings"
)

type config struct {
	seed   string
	start  int
	length int
}

func main() {
	lines := util.ReadLines("day08/input.txt")
	cfg := parseLines(lines)

	fmt.Println("result part 1:", solvePart1(cfg))
	fmt.Println("result part 2:", solvePart2(cfg))
}

func parseLines(lines []string) config {
	var cfg config

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 || len(fields) > 3 {
			panic(fmt.Errorf("invalid line %q", line))
		}

		switch fields[0] {
		case "Seed:":
			if len(fields) != 2 {
				panic(fmt.Errorf("invalid seed line %q", line))
			}
			cfg.seed = fields[1]
		case "Password":
			if len(fields) != 3 {
				panic(fmt.Errorf("invalid password line %q", line))
			}
			n := util.MustAtoi(fields[2])
			switch fields[1] {
			case "start:":
				cfg.start = n
			case "length:":
				cfg.length = n
			default:
				panic(fmt.Errorf("unknown password field %q in %q", fields[1], line))
			}
		default:
			panic(fmt.Errorf("invalid line %q", line))
		}
	}

	return cfg
}

func runeAt(seed []rune, idx int) rune {
	seedLen := len(seed)
	for idx >= seedLen {
		appendedIdx := idx - seedLen
		step := int(math.Sqrt(float64(2 * appendedIdx)))
		for step*(step+1)/2 <= appendedIdx {
			step++
		}
		for step*(step-1)/2 > appendedIdx {
			step--
		}

		blockStart := step * (step - 1) / 2
		blockOffset := appendedIdx - blockStart
		srcEnd := 2*step - 2
		idx = srcEnd - blockOffset
	}
	return seed[idx]
}

func findPassword(cfg config, offset int) string {
	seed := []rune(cfg.seed)
	start := cfg.start + offset - 1

	res := make([]rune, cfg.length)
	for i := range cfg.length {
		res[i] = runeAt(seed, start+i)
	}

	return string(res)
}

func solvePart1(cfg config) string {
	return findPassword(cfg, 0)
}

func solvePart2(cfg config) string {
	return findPassword(cfg, 100_000_000_000_000)
}
