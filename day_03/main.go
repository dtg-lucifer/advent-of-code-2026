package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Point struct {
	x, y int
}

// Part 1
// Straight squares
func part1(grid []string) int {
	rows := len(grid)
	cols := len(grid[0])

	trees := make(map[Point]bool)

	for r := range rows {
		for c := range cols {
			if grid[r][c] == '#' {
				trees[Point{r, c}] = true
			}
		}
	}

	count := 0

	for p1 := range trees {
		for p2 := range trees {
			r1, c1 := p1.x, p1.y
			r2, c2 := p2.x, p2.y

			if r1 == r2 && c2 > c1 {
				side := c2 - c1

				if trees[Point{r1 + side, c1}] &&
					trees[Point{r1 + side, c2}] {
					count++
				}
			}
		}
	}

	return count
}

// // Part 2
// // Skewed squares
func part2(grid []string) int {
	trees := make(map[Point]bool)

	for r, row := range grid {
		for c := range row {
			if row[c] == '#' {
				trees[Point{r, c}] = true
			}
		}
	}

	count := 0

	for p1 := range trees {
		for p2 := range trees {
			x1, y1 := p1.x, p1.y
			x2, y2 := p2.x, p2.y

			if x2 <= x1 || y2 < y1 {
				continue
			}

			dx := x2 - x1
			dy := y2 - y1

			p3 := Point{x1 - dy, y1 + dx}
			p4 := Point{x2 - dy, y2 + dx}

			if trees[p3] && trees[p4] {
				count++
			}
		}
	}

	return count
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var grid []string

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line != "" {
			grid = append(grid, line)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(part1(grid))
	fmt.Println(part2(grid))
}
