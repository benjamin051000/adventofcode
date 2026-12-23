package main

import (
	"fmt"
	"os"
	"strings"
)

func CountSquaresOfSize(grid []string, square_size int) int {
	num_squares := 0
	for r := 0; r < len(grid)-square_size; r++ {
		for c := 0; c < len(grid[0])-square_size; c++ {
			tl := grid[r][c]
			tr := grid[r][c+square_size]
			bl := grid[r+square_size][c]
			br := grid[r+square_size][c+square_size]
			if tl == '#' && tr == '#' && bl == '#' && br == '#' {
				num_squares++
			}
		}
	}
	return num_squares
}

func CountSquares(map_ string) int {
	grid := strings.Split(map_, "\n")
	num_rows := len(grid) // Assume num_cols == num_rows

	total_squares := 0
	for l := 1; l < num_rows; l++ {
		total_squares += CountSquaresOfSize(grid, l)
	}

	return total_squares
}

func main() {
	f, err := os.ReadFile("day03/day03_input")
	if err != nil {
		panic("Couldn't read input file.")
	}
	map_ := string(f)
	total_squares := CountSquares(map_)
	fmt.Println(total_squares)
}
