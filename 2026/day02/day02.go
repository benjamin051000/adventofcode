package main

import (
	"fmt"
	"os"
	"strings"
)

// r:
// 0 -> 6
// 1 -> 5
// 2 -> 4
// 3 -> 3
// 4 -> 2
// 5 -> 1
// 6 -> 12
// o:
// 0 -> 1
// 1 -> 6
// 2 -> 5
// 3 -> 4
// 4 -> 3
// 5 -> 2
// 6 -> 1
// 7 -> 12

func TotalDisplacement(program string) int {
	current_position := rune('r')
	displacement := 0
	for _, to := range program {
		displacement += Displacement(current_position, to)
		current_position = to
	}
	return displacement
}

func Displacement(from rune, to rune) int {
	f := strings.IndexRune("roygbv", from)
	// This has the next one in front of you.
	to_str := "roygbvroygbv"[f+1:]
	// Compensate for the f + 1 earlier
	t := strings.IndexRune(to_str, to) + f + 1
	return t - f
}

func Rearrange(program string) string {
	counts := make([]int, 6)
	for i, c := range "rvbgyo" {
		counts[i] = strings.Count(program, string(c))
	}
	// Make the new program
	var new_prog string
	for i, count := range counts {
		new_prog += strings.Repeat(string("rvbgyo"[i]), count)
	}
	return new_prog
}

func main() {
	f, err := os.ReadFile("day02/day02_input")
	if err != nil {
		panic("Couldn't read input file.")
	}
	program := string(f)

	total := TotalDisplacement(program)
	fmt.Println(total)

	new_prog := Rearrange(program)
	rearranged_total := TotalDisplacement(new_prog)
	fmt.Println("Rearranged:", rearranged_total)
}
