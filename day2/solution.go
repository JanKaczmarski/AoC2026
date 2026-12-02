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

func SolvePart1(input io.Reader) (int, error) {
	line, err := readLine(input)
	if err != nil {
		return 0, err
	}

	return computeLineDistance(line)
}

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
