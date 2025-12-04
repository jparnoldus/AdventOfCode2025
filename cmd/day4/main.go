package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("Could not open input file")
	}

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatal(err)
	}

	input := string(data)
	lines := strings.Split(input, "\r\n")

	var grid [][]string
	for _, line := range lines {
		grid = append(grid, strings.Split(line, ""))
	}

	DoPartOne(grid)
	DoPartTwo(grid)
}

const RollOfPaper = "@"

func DoPartOne(grid [][]string) {
	var accessibleRolls int
	for y, line := range grid {
		for x, character := range line {
			if character == RollOfPaper {
				count := countNeighbours(grid, x, y)
				if count < 4 {
					accessibleRolls++
				}
			}
		}
	}
	fmt.Println(accessibleRolls)
}

func DoPartTwo(grid [][]string) {
	fmt.Println(DoThing(grid))
}

const Floor = "."

func DoThing(grid [][]string) int {
	var removed int
	gridCopy := grid
	for y, line := range grid {
		for x, character := range line {
			if character == RollOfPaper {
				count := countNeighbours(grid, x, y)
				if count < 4 {
					gridCopy[y][x] = Floor
					removed++
				}
			}
		}
	}
	if removed > 0 {
		return removed + DoThing(gridCopy)
	} else {
		return 0
	}
}

func countNeighbours(grid [][]string, x, y int) int {
	var count int
	for i := y - 1; i <= y+1; i++ {
		if i < 0 || i >= len(grid) {
			continue
		}
		for j := x - 1; j <= x+1; j++ {
			if j < 0 || j >= len(grid[i]) {
				continue
			}
			if i == y && j == x {
				continue
			}
			if grid[i][j] == RollOfPaper {
				count++
			}
		}
	}
	return count
}
