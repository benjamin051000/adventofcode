package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	var tests = []struct {
		program  string
		distance int
	}{
		{"o", 1},
		{"r", 6},
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		testname := fmt.Sprintf("%s,%d", tt.program, tt.distance)
		t.Run(testname, func(t *testing.T) {
			result := TotalDisplacement(tt.program)
			if result != tt.distance {
				t.Errorf("got %d, expected %d", result, tt.distance)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	var tests = []struct {
		program  string
		distance int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		testname := fmt.Sprintf("%s,%d", tt.program, tt.distance)
		t.Run(testname, func(t *testing.T) {
			new_prog := Rearrange(tt.program)
			fmt.Println(new_prog)
			result := TotalDisplacement(new_prog)
			if result != tt.distance {
				t.Errorf("got %d, expected %d", result, tt.distance)
			}
		})
	}
}
