package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	b, _ := os.ReadFile("input.txt")
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")

	fmt.Println(len(lines))

	invCodes := make(map[string]int)
	solution := 1
	partTwo := 1

	for _, line := range lines {
		if _, ok := invCodes[line]; ok {
			invCodes[line] = invCodes[line] + 1
		} else {
			invCodes[line] = 1
		}
	}

	mostCodes := slices.SortedFunc(maps.Keys(invCodes), func(a, b string) int {
		return cmp.Compare(invCodes[b], invCodes[a]) // Swap a and b for descending
	})

	leastCodes := slices.SortedFunc(maps.Keys(invCodes), func(a, b string) int {
		return cmp.Compare(invCodes[a], invCodes[b])
	})

	for _, k := range mostCodes[:min(3, len(mostCodes))] {
		code, _ := strconv.Atoi(k)
		solution = solution * code
	}

	for _, k := range leastCodes[:min(3, len(leastCodes))] {
		code, _ := strconv.Atoi(k)
		partTwo = partTwo * code
	}

	fmt.Println(solution)
	fmt.Println(partTwo)
}
