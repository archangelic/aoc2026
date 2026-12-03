package main

import (
	"fmt"
	"os"
	"strings"
)

type Point struct {
	R, C int
}

func mapTrees(forest string) map[Point]bool {
	trees := map[Point]bool{}
	for r, line := range strings.Fields(forest) {
		for c, plot := range line {
			if plot == '#' {
				trees[Point{r, c}] = true
			}
		}
	}
	return trees
}

func countSquares(forest string) int {
	trees := mapTrees(forest)
	width := len(strings.Fields(forest)[0])
	squares := 0

	for tree := range trees {
		for c := tree.C + 1; c < width; c++ {
			if !trees[Point{tree.R, c}] {
				continue
			}
			size := c - tree.C
			if trees[Point{tree.R + size, c}] && trees[Point{tree.R + size, tree.C}] {
				squares++
			}
		}
	}
	return squares
}

func countAllSquares(forest string) int {
	trees := mapTrees(forest)
	squares := 0

	for a := range trees {
		for b := range trees {
			if a == b {
				continue
			}
			dr := b.R - a.R
			dc := b.C - a.C
			c := Point{b.R + dc, b.C - dr}
			d := Point{a.R + dc, a.C - dr}
			if trees[c] && trees[d] {
				squares++
			}
		}
	}
	return squares / 4
}

func main() {
	b, _ := os.ReadFile("input.txt")

	fmt.Println("Squares:", countSquares(string(b)))
	fmt.Println("All Squares:", countAllSquares(string(b)))
}
