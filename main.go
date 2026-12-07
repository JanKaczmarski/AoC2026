package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"jankaczmarski/aoc2026/day1"
	"jankaczmarski/aoc2026/day2"
	"jankaczmarski/aoc2026/day3"
	"jankaczmarski/aoc2026/day4"
	"jankaczmarski/aoc2026/day5"
)

type solverFunc func(io.Reader) (int, error)

type dayConfig struct {
	day       int
	inputPath string
	part1     solverFunc
	part2     solverFunc
}

var days = []dayConfig{
	{day: 1, inputPath: "input/day1.txt", part1: day1.SolvePart1, part2: day1.SolvePart2},
	{day: 2, inputPath: "input/day2.txt", part1: day2.SolvePart1, part2: day2.SolvePart2},
	{day: 3, inputPath: "input/day3.txt", part1: day3.SolvePart1, part2: day3.SolvePart2},
	{day: 4, inputPath: "input/day4.txt", part1: day4.SolvePart1, part2: day4.SolvePart2},
	{day: 5, inputPath: "input/day5.txt", part1: day5.SolvePart1, part2: day5.SolvePart2},
}

func main() {
	var errs []error

	for _, d := range days {
		if err := runPart(d.day, 1, d.inputPath, d.part1); err != nil {
			errs = append(errs, err)
		}
		if err := runPart(d.day, 2, d.inputPath, d.part2); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		fmt.Printf("\nFAIL: %d part(s) failed:\n", len(errs))
		for _, err := range errs {
			fmt.Printf("  - %v\n", err)
		}
		os.Exit(1)
	}
}

func runPart(day, part int, path string, solve solverFunc) error {
	if solve == nil {
		return nil
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Printf("FAIL Day %2d Part %d\n", day, part)
		return fmt.Errorf("day %d part %d: open input: %w", day, part, err)
	}
	defer file.Close()

	start := time.Now()
	res, err := solve(file)
	elapsed := time.Since(start)
	if err != nil {
		fmt.Printf("FAIL Day %2d Part %d (%s)\n", day, part, elapsed)
		return fmt.Errorf("day %d part %d: %w", day, part, err)
	}

	fmt.Printf("PASS Day %2d Part %d: %-15d (%s)\n", day, part, res, elapsed)
	return nil
}
