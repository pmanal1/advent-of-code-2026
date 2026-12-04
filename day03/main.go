package main

import (
	_ "embed"
	"fmt"
	"strings"
	"log"
)

//go:embed input.txt
var input string

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	
	// make the map
	grid := make([][]bool, len(lines))
	for i, line := range lines {
		grid[i] = make([]bool, len(line))

		for j, char := range line {
			switch char {
			case '#':
				grid[i][j] = true
			case '.':
				grid[i][j] = false
			default:
				log.Fatal("wut")
			}

		}
	}
	//fmt.Println(grid)

	fmt.Println("part 1: ", part1(grid))
	fmt.Println("part 2: ", part2(grid))
}

func part1(grid [][]bool) int {
	numSquares := 0
	for i, line := range grid {
		for j, tree := range line {
			if tree {
				numSquares += countSquares(j, i, grid)
			}
		}
	}

	return numSquares
}

// given a tree, how many squares does it have?
func countSquares(x int, y int, grid [][]bool) int {
	numSquares := 0
	for d := 1; x+d < len(grid[y]) && y+d < len(grid); d++ {
		if grid[y][x+d] && grid[y+d][x] && grid[y+d][x+d] {
			numSquares += 1
		}
	}

	return numSquares
}

func part2(grid [][]bool) int {
	numSquares := 0
	for i, line := range grid {
		for j, tree := range line {
			if tree {
				//fmt.Printf("starting coordinate (%v, %v)\n", j, i)
				numSquares += countSquaresPart2(j, i, grid)
			}
		}
	}

	return numSquares
}

// i hate vectors so much
// distance doesn't work anymore, treat each corner as a vector
// d -> v(a, b), where v is the vector change from the original tree
func countSquaresPart2(x int, y int, grid [][]bool) int {
	numSquares := 0
	for b := 0; y+b < len(grid); b++ {
		for a := 1; x+a < len(grid[y]) && y+a < len(grid) && y+b+a < len(grid) && x-b >= 0; a++ {
			//fmt.Println("checking for square...")
			//fmt.Printf("checking coordinate (%v, %v)\n", x+a, y+b)
			//fmt.Printf("checking coordinate (%v, %v)\n", x-b, y+a)
			//fmt.Printf("checking coordinate (%v, %v)\n", x-b+a, y+b+a)
			if grid[y+b][x+a] && grid[y+a][x-b] && grid[y+b+a][x+a-b] {
				numSquares += 1
			}
		}
	} 
	return numSquares
}
