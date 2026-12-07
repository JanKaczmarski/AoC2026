package day5

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// backtracking with depth 3 and using the available
// operations, only unique numbers count (no repetitions)
// 1. number representation - could be just int
// 2. create each function - it takes the value(s) that
// parametrise it
// 3. have a list of operations (operation, args...)
// 4. when 3 operaitons applied add the result value to a set

type operation func(int) int

type state struct {
	val, depth int
}

func SolvePart1(input io.Reader) (int, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return -1, err
	}

	operations, err := parseInputLine(string(data))
	if err != nil {
		return -1, err
	}

	results := make(map[int]struct{})
	backtrack(0, 3, math.MaxInt, operations, make(map[state]struct{}), results)

	sum := 0
	for val := range results {
		sum += val
	}
	return sum, nil
}

func SolvePart2(input io.Reader) (int, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return -1, err
	}

	operations, err := parseInputLine(string(data))
	if err != nil {
		return -1, err
	}

	results := make(map[int]struct{})
	backtrack(0, -1, 9999, operations, make(map[state]struct{}), results)

	sum := 0
	for val := range results {
		sum += val
	}
	return sum, nil
}

// depth < 0 means unbounded depth (record every reachable value)
func backtrack(val, depth, maxVal int, operations []operation, visited map[state]struct{}, results map[int]struct{}) {
	s := state{val, depth}
	if _, seen := visited[s]; seen {
		return
	}
	visited[s] = struct{}{}

	if depth == 0 {
		results[val] = struct{}{}
		return
	}
	if depth < 0 {
		results[val] = struct{}{}
	}

	nextDepth := depth
	if depth > 0 {
		nextDepth--
	}

	for _, op := range operations {
		next := op(val)
		if next > maxVal {
			continue
		}
		backtrack(next, nextDepth, maxVal, operations, visited, results)
	}
}

func Append(digit int) operation {
	return func(val int) int {
		val *= 10 // make space for new rightmost digit
		val += digit
		return val
	}
}

func Multiply(digit int) operation {
	return func(val int) int {
		return val * digit
	}
}

func Divide(digit int) operation {
	return func(val int) int {
		return val / digit
	}
}

func Replace(a, b int) operation {
	oldStr, newStr := strconv.Itoa(a), strconv.Itoa(b)
	return func(val int) int {
		replaced := strings.ReplaceAll(strconv.Itoa(val), oldStr, newStr)
		res, _ := strconv.Atoi(replaced)
		return res
	}
}

// Modifies screen to display the octal representation
func Oct() operation {
	return func(val int) int {
		octalRepr := strconv.FormatInt(int64(val), 8)
		res, _ := strconv.Atoi(octalRepr)
		return res
	}
}

func Backspace() operation {
	return func(val int) int {
		return val / 10
	}
}

// splits the input line into list of operations with arguments
func parseInputLine(line string) ([]operation, error) {
	line = strings.TrimSpace(line)
	line = strings.ReplaceAll(line, "]", "")
	line = strings.ReplaceAll(line, " ", "")
	splitLine := strings.Split(line, "[")
	if len(splitLine) < 2 {
		return nil, fmt.Errorf("no operations found in input")
	}
	splitLine = splitLine[1:] // skip the empty string first element

	operations := make([]operation, 0, len(splitLine))
	for _, element := range splitLine {
		switch {
		case element == "oct":
			operations = append(operations, Oct())
		case element == "bksp":
			operations = append(operations, Backspace())
		case strings.HasPrefix(element, "*"):
			a, err := strconv.Atoi(element[1:])
			if err != nil {
				return nil, fmt.Errorf("invalid multiply op %q: %w", element, err)
			}
			operations = append(operations, Multiply(a))
		case strings.HasPrefix(element, "/"):
			a, err := strconv.Atoi(element[1:])
			if err != nil {
				return nil, fmt.Errorf("invalid divide op %q: %w", element, err)
			}
			operations = append(operations, Divide(a))
		case strings.Contains(element, "->"):
			left, right, _ := strings.Cut(element, "->")
			a, err := strconv.Atoi(left)
			if err != nil {
				return nil, fmt.Errorf("invalid replace op %q: %w", element, err)
			}
			b, err := strconv.Atoi(right)
			if err != nil {
				return nil, fmt.Errorf("invalid replace op %q: %w", element, err)
			}
			operations = append(operations, Replace(a, b))
		default:
			a, err := strconv.Atoi(element)
			if err != nil {
				return nil, fmt.Errorf("unknown operation %q: %w", element, err)
			}
			operations = append(operations, Append(a))
		}
	}

	return operations, nil
}
