package day2

import (
	"bytes"
	"fmt"
	"io"
)

type Color int

const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
	numColors
)

func parseColor(b byte) (Color, bool) {
	switch b {
	case 'r':
		return Red, true
	case 'o':
		return Orange, true
	case 'y':
		return Yellow, true
	case 'g':
		return Green, true
	case 'b':
		return Blue, true
	case 'v':
		return Violet, true
	default:
		return 0, false
	}
}

func (c Color) DistanceTo(next Color) int {
	return (int(next)-int(c)+int(numColors)-1)%int(numColors) + 1
}

func readLine(input io.Reader) ([]byte, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}
	return bytes.TrimSpace(data), nil
}

func computeLineDistance(line []byte) (int, error) {
	current := Red
	res := 0

	for _, b := range line {
		next, ok := parseColor(b)
		if !ok {
			return 0, fmt.Errorf("invalid color waypoint: %q", b)
		}
		res += current.DistanceTo(next)
		current = next
	}

	return res, nil
}

// Compute total distance by assigning indexes to colors and computing the
// travel cost with Modulo operations
func SolvePart1(input io.Reader) (int, error) {
	line, err := readLine(input)
	if err != nil {
		return 0, err
	}

	return computeLineDistance(line)
}

// The most optimal setup is rrrvvv...
// The formula would be:
// 1. Start with red (0), move all the reds to the front - they're travel dist between each is 6
// 2. With all reds handled move to furthest element violet (5) and also move them to the front (after red)
// 3. Do the same with furthest from violet (the idx will be 4)
// 4. do this recursively, in the end use computeLineLength helper to get the longest travel distance
func SolvePart2(input io.Reader) (int, error) {
	line, err := readLine(input)
	if err != nil {
		return 0, err
	}

	curSortingTarget := Red
	sortedIdx := 0

	for range numColors {
		for i := sortedIdx; i < len(line); i++ {
			curColor, ok := parseColor(line[i])
			if !ok {
				return 0, fmt.Errorf("invalid color waypoint: %q", line[i])
			}
			if curColor == curSortingTarget {
				line[sortedIdx], line[i] = line[i], line[sortedIdx]
				sortedIdx++
			}
		}
		// update to new furthest waypoint
		curSortingTarget = (curSortingTarget - 1 + numColors) % numColors
	}

	return computeLineDistance(line)
}
