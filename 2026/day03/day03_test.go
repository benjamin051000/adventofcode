package main

import (
	"fmt"
	s "strings"
	"testing"
)

var p1_tests = []struct {
	map_  string
	total int
}{
	{s.TrimSpace(`
#...#
.....
.....
.....
#...#
`), 1},
	{s.TrimSpace(`
.#..#
.....
.....
.#..#
.....
`), 1},
	{s.TrimSpace(`
.....
.....
.##..
.##..
.....
`), 1},
	{s.TrimSpace(`
#.###
.##.#
##.##
.#.#.
.##.#
`), 1},
	{s.TrimSpace(`
#..#
.##.
.##.
#..#
`), 2},
	{s.TrimSpace(`
#...#
.....
..#.#
.....
#.#.#
`), 2},
	{s.TrimSpace(`
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`), 2},
	{s.TrimSpace(`
.##..
.##.#
.....
#.##.
..##.
`), 2},
	{s.TrimSpace(`
#.#.#
.....
#.#.#
.....
#.#.#
`), 5},
	{s.TrimSpace(`
#####
#####
#####
#####
#####
`), 30},
}

func TestPart1(t *testing.T) {
	for i, tt := range p1_tests {
		testname := fmt.Sprintf("#%d:%d", i, tt.total)
		t.Run(testname, func(t *testing.T) {
			result := CountSquares(tt.map_)
			if result != tt.total {
				t.Errorf("Expected %d, got %d", tt.total, result)
			}
		})
	}
}

var p2_tests = []struct {
	map_  string
	total int
}{
	{s.TrimSpace(`
#...#
.....
.....
.....
#...#
	`), 1},
	{s.TrimSpace(`
.#...
....#
.....
#....
...#.
	`), 1},
	{s.TrimSpace(`
..#..
.....
#...#
.....
..#..
	`), 1},
	{s.TrimSpace(`
....#..
.......
#......
.......
......#
.......
..#....
	`), 1},
	{s.TrimSpace(`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#
	`), 6},
	{s.TrimSpace(`
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..
	`), 6},
	{s.TrimSpace(`
	#.###
.##.#
##.##
.#.#.
.##.#
	`), 5},
	{s.TrimSpace(`
	#######
#######
#######
#######
#######
#######
#######
	`), 196},
}

func TestPart2(t *testing.T) {
	for i, tt := range p2_tests {
		testname := fmt.Sprintf("#%d:%d", i, tt.total)
		t.Run(testname, func(t *testing.T) {
			result := CountSquares(tt.map_)
			if result != tt.total {
				t.Errorf("Expected %d, got %d", tt.total, result)
			}
		})
	}
}
