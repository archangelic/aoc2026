package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	b, _ := os.ReadFile("input.txt")
	instructions := strings.Split(strings.Trim(string(b), "\n"), "")
	fmt.Println("Total Distance: ", totaldistance(instructions))
	fmt.Println("Max Distance: ", totaldistance(sortInstructions(instructions)))
}

func sortInstructions(instructions []string) []string {
	sortedInstructions := slices.SortedFunc(slices.Values(instructions), func(a, b string) int {
		return cmp.Compare(waypoint(a), waypoint(b))
	})
	return sortedInstructions
}

func totaldistance(instructions []string) int {
	currentPos := "r"
	totalDistance := 0
	for _, nextPos := range instructions {
		totalDistance += getDistance(currentPos, nextPos)
		currentPos = nextPos
	}
	return totalDistance
}

func getDistance(currentPos string, nextPos string) int {
	d := waypoint(currentPos) - waypoint(nextPos)
	if d <= 0 {
		d += 6
	}
	return d
}

func waypoint(nextPos string) int {
	switch nextPos {
	case "r":
		return 0
	case "o":
		return 1
	case "y":
		return 2
	case "g":
		return 3
	case "b":
		return 4
	case "v":
		return 5
	default:
		return 6
	}
}
