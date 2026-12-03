package main

import (
	"strings"
	"testing"
)

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "one",
			input: `
#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "two",
			input: `
.#..#
.....
.....
.#..#
.....`,
			want: 1,
		},
		{
			name: "three",
			input: `
.....
.....
.##..
.##..
.....`,
			want: 1,
		},
		{
			name: "four",
			input: `
#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 1,
		},
		{
			name: "five",
			input: `
#..#
.##.
.##.
#..#`,
			want: 2,
		},
		{
			name: "six",
			input: `
#...#
.....
..#.#
.....
#.#.#`,
			want: 2,
		},
		{
			name: "seven",
			input: `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			want: 2,
		},
		{
			name: "eight",
			input: `
.##..
.##.#
.....
#.##.
..##.`,
			want: 2,
		},
		{
			name: "nine",
			input: `
#.#.#
.....
#.#.#
.....
#.#.#`,
			want: 5,
		},
		{
			name: "ten",
			input: `
#####
#####
#####
#####
#####`,
			want: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.TrimPrefix(tt.input, "\n") + "\n"
			if got := countSquares(input); got != tt.want {
				t.Errorf("countSquares() = %d, want %d\ninput:\n%s", got, tt.want, input)
			}
		})
	}
}

func TestCountAllSquares(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name: "one",
			input: `
#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		{
			name: "two",
			input: `
.#...
....#
.....
#....
...#.`,
			want: 1,
		},
		{
			name: "three",
			input: `
..#..
.....
#...#
.....
..#..`,
			want: 1,
		},
		{
			name: "four",
			input: `
....#..
.......
#......
.......
......#
.......
..#....`,
			want: 1,
		},
		{
			name: "five",
			input: `
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			want: 6,
		},
		{
			name: "six",
			input: `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			want: 6,
		},
		{
			name: "seven",
			input: `
#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 5,
		},
		{
			name: "eight",
			input: `
#######
#######
#######
#######
#######
#######
#######`,
			want: 196,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := strings.TrimPrefix(tt.input, "\n") + "\n"
			if got := countAllSquares(input); got != tt.want {
				t.Errorf("countSquares() = %d, want %d\ninput:\n%s", got, tt.want, input)
			}
		})
	}
}
