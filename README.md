# Advent of Code 2026 — Go

My solutions for [Advent of Code 2026](https://adventofcode.com/2026), written in Go.

## Solutions

| Day | Solution | Summary |
| --- | --- | --- |
| 01 | [day01/main.go](day01/main.go) | Find the product of the 3 most and 3 least frequent numbers |
| 02 | [day02/main.go](day02/main.go) | Compute cyclic steps along a color wheel, then reorder the sequence for maximum distance |
| 03 | [day03/main.go](day03/main.go) | Count axis-aligned and rotated squares formed by `#` tiles on a grid |
| 04 | [day04/main.go](day04/main.go) | Find the shortest repeating pattern length in strings containing `?` wildcards |
| 05 | [day05/main.go](day05/main.go) | Sum all numbers reachable on a custom calculator within a step limit or value cap |
| 06 | [day06/main.go](day06/main.go) | Locate the center of a grid graph and reconstruct a target node's coordinates from pinned landmarks |
| 07 | [day07/main.go](day07/main.go) | Resolve relative position clues between landmarks to find hidden coordinates |
| 08 | [day08/main.go](day08/main.go) | Extract a password substring from an exponentially growing mirrored sequence without building it |
| 09 | [day09/main.go](day09/main.go) | Reconstruct missing pipe tiles on a grid without forming premature closed loops |
| 10 | [day10/main.go](day10/main.go) | Find the fewest moves to guide robots to shelters individually and in broadcast mode |
| 11 | [day11/main.go](day11/main.go) | Run a conditional accumulator program forward, then count all starting IDs that output `2026` |
| 12 | [day12/main.go](day12/main.go) | Find the shortest path across a recursively expanded workshop of nested rooms |

Shared grid, parsing, and file I/O helpers in [util/utils.go](util/utils.go).

## Running

Place your puzzle input at `dayXX/input.txt`, then run any day from the repository root:

```sh
go run ./day10
```

Run all days:

```sh
# bash
for d in day*/; do echo "=== $d ==="; go run "./$d"; done

# fish
for d in day*/
    echo "=== $d ==="
    go run "./$d"
end
```
