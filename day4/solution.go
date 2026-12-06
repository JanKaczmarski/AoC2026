package day4

import (
	"bufio"
	"bytes"
	"io"
	"fmt"
)

// come up with solution for the least expensive way to reproduce a single barcode

// at modulo what position given color has to be
// eg: ??bg?v?? - 3 elements with distance of 4 -> b at 0, g at 1 and v at 3
// ie. we have to keep these distances and the rest is w/e
// bgrv would be the initial but it doesn't work bcs of prefix -> so in fact b is not at 0
// but the b is at 2 (?-0, ?-1, b-2, g-3, ?-0, v-1) so now we have: Xvbg - where X can be any color

// o??v???y o-0, v-3, y-7 -> What should be the "modulo base" - the max distance between known colors
// 3-0 = 3, 7 - 3 = 4 -> We base on 4 (as we can fit every known barcode in this sequence)
// o??v???y (4 base)
// 01230123 - invalid as v and y have the same modulo - we have to get bigger result
// o??v???y (5 base)
// 01234012 -> oXyvX
// -> start at max diff between valid colors check if each get differnet "id" via modulo
// if not increase the modulo base (length of input) else return the result
//
// How to handle duplicates?
// oo?v???y (4 base - biggest diff)
// 01230123 o-[0,1], v-3, y-3 - invalid (vy collide)
// oo?v???y (5 base)
// 01234012 o-[0,1], v-3, y-2 -> ooyvX
// we assign the indexes to color as list not the single int
//
// Big gap
// o?????v
// 0123456 -> gap = 6 but can handle with 2, maybe start with number of colors instead of gap?
// this should work for small input such as we have

func SolvePart1(input io.Reader) (int, error) {
	scanner := bufio.NewScanner(input)

	res := 0
	for scanner.Scan() {
		res += reprintCost(scanner.Bytes())
	}

	if err := scanner.Err(); err != nil {
		return 0, err
	}

	return res, nil
}

func SolvePart2(input io.Reader) (int, error) {
	data, err := io.ReadAll(input)
	if err != nil {
		return -1, err
	}

	singleLineConcat := bytes.Replace(data, []byte("\n"), []byte(""), -1)
	fmt.Printf("Single line (first 20): %s\n", singleLineConcat[:20])

	return reprintCost([]byte(singleLineConcat)), nil
}

func reprintCost(barcode []byte) int {
	for p := 1; p < len(barcode); p++ {
		if isValidPeriod(barcode, p) {
			return p
		}
	}
	return len(barcode)
}

// check if color is correct given the period p inside a barcode
func isValidPeriod(barcode []byte, p int) bool {
	for start := 0; start < p; start++ {
		var color byte
		for i := start; i < len(barcode); i += p {
			c := barcode[i]
			if c == '?' {
				continue
			}
			if color == 0 {
				color = c
			} else if color != c {
				return false
			}
		}
	}
	return true
}
