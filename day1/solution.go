package day1

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"
)

type countedKeys struct {
	key   int
	value int
}

// countRows counts how many times each row repeats in the file
// it returns a special tuple struct with repetitions count of each row
// is stored alongside of it
func countRows(input io.Reader) ([]countedKeys, error) {
	scanner := bufio.NewScanner(input)
	counter := make(map[int]int)

	// lines are 3chars length so safe to scan
	for scanner.Scan() {
		key, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("parse input row %q: %w", scanner.Text(), err)
		}
		counter[key]++
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan input: %w", err)
	}

	counterSlice := make([]countedKeys, 0, len(counter))
	for k, v := range counter {
		counterSlice = append(counterSlice, countedKeys{
			key:   k,
			value: v,
		})
	}

	slices.SortFunc(counterSlice, func(a, b countedKeys) int {
		return cmp.Compare(a.value, b.value)
	})

	return counterSlice, nil
}

// Count rows -> sort rows -> take 3 largest ones
func SolvePart1(input io.Reader) (int, error) {
	counterSlice, err := countRows(input)
	if err != nil {
		return 0, fmt.Errorf("count rows: %w", err)
	}
	if len(counterSlice) < 3 {
		return 0, fmt.Errorf("need at least 3 distinct keys, got %d", len(counterSlice))
	}

	res := 1
	// 3 largest
	for _, ck := range counterSlice[len(counterSlice)-3:] {
		res *= ck.key
	}
	return res, nil
}

// Count rows -> sort rows -> take 3 smallest ones
func SolvePart2(input io.Reader) (int, error) {
	counterSlice, err := countRows(input)
	if err != nil {
		return 0, fmt.Errorf("count rows: %w", err)
	}
	if len(counterSlice) < 3 {
		return 0, fmt.Errorf("need at least 3 distinct keys, got %d", len(counterSlice))
	}

	res := 1
	// 3 smallest
	for _, ck := range counterSlice[:3] {
		res *= ck.key
	}
	return res, nil
}
