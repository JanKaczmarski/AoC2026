package day3

import (
	"bufio"
	"fmt"
	"io"
)

type mapElement int

const (
	tree mapElement = iota
	ground
	numMapElements
)

func parseMapElement(b byte) (mapElement, bool) {
	switch b {
	case '#':
		return tree, true
	case '.':
		return ground, true
	default:
		return 0, false
	}
}

func loadGrid(input io.Reader) ([][]mapElement, error) {
	scanner := bufio.NewScanner(input)
	grid := make([][]mapElement, 0)

	for scanner.Scan() {
		grid = append(grid, []mapElement{})
		line := scanner.Bytes()
		for _, val := range line {
			parsedVal, ok := parseMapElement(val)
			if !ok {
				return nil, fmt.Errorf("Invalid map element in input: %s", string(val))
			}
			last_idx := len(grid) - 1
			grid[last_idx] = append(grid[last_idx], parsedVal)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return grid, nil
}

func hasSquare(grid [][]mapElement, i, j, sideLength, rotation int) bool {
	topLeft := grid[i][j+rotation]
	topRight := grid[i+rotation][j+sideLength]
	bottomRight := grid[i+sideLength][j+sideLength-rotation]
	bottomLeft := grid[i+sideLength-rotation][j]

	return topLeft == tree && topRight == tree && bottomRight == tree && bottomLeft == tree
}


// solve is a helper to that reduced boilerplate for part1 and part2 treating
// part1 as a subset of part2 that doesn't allow rotations
func solve(input io.Reader, allowRotation bool) (int, error) {
	grid, err := loadGrid(input)
	if err != nil {
		return 0, err
	}
	if len(grid) == 0 {
		return 0, nil
	}

	n, m := len(grid), len(grid[0])
	res := 0

	for i := range n {
		for j := range m {
			if !allowRotation && grid[i][j] == ground {
				continue
			}

			// go to all possible squares from this tile
			for sideLength := 1; i+sideLength < n && j+sideLength < m; sideLength++ {
				maxRotation := 1
				if allowRotation {
					// rotation < sideLength prevents double-counting the same square
					maxRotation = sideLength
				}

				for rotation := range maxRotation {
					if hasSquare(grid, i, j, sideLength, rotation) {
						res += 1
					}
				}
			}
		}
	}

	return res, nil
}

// Brute force - go through each tile and if "#" treat it as top left corner of a square, then asses each possible
// square by looking if all 4 required tiles have tree on them
func SolvePart1(input io.Reader) (int, error) {
	return solve(input, false)
}

// maybe lets go with "rotation" parameter as well on top of sideLength
// - only thing to consider is when the rotation is too big (it could cause double counting of the same square)
func SolvePart2(input io.Reader) (int, error) {
	return solve(input, true)
}
