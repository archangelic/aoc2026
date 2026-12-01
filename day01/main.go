package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	b, _ := os.ReadFile("input.txt")
	invCodes, err := convLines(string(b))
	if err != nil {
		log.Fatal(err)
	}
	r := ranked(invCodes)
	fmt.Println("Part 1: ", multiply(r[:min(3, len(r))]))
	fmt.Println("Part 2: ", multiply(r[max(0, len(r)-3):]))

}

func convLines(s string) ([]int, error) {
	var invCodes []int
	for _, f := range strings.Fields(s) {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, err
		}
		invCodes = append(invCodes, n)
	}
	return invCodes, nil
}

func ranked(invCodes []int) []int {
	counts := make(map[int]int)
	for _, invCode := range invCodes {
		counts[invCode]++
	}
	return slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})
}

func multiply(invCodes []int) int {
	result := 1
	for _, invCode := range invCodes {
		result *= invCode
	}
	return result
}
