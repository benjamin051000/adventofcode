package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func parse_input(s string) []int {
	lines := strings.Split(s, "\n")
	// The input text ends with a newline, so the last
	// element out of Split is not real data.
	lines = lines[:len(lines)-1]

	var nums []int
	for i, line := range lines {
		// int conversion is not required, but saves memory.
		n, err := strconv.Atoi(line)
		if err != nil {
			fmt.Printf("%d. \"%s\" failed to parse.\n", i, line)

			panic("Input did not parse successfully.")
		}
		nums = append(nums, n)
	}
	return nums
}

// key: element itself
// value: number of times element was counted in the list.
func counter(nums []int) map[int]int {
	m := map[int]int{}
	for _, num := range nums {
		v, exists := m[num]
		if exists {
			m[num] = v + 1
		} else {
			m[num] = 1
		}
	}
	return m
}

func top(cnt map[int]int, n int) []int { return _top(cnt, n, false) }
func bot(cnt map[int]int, n int) []int { return _top(cnt, n, true) }

// returns a list of the top n elements in a counter.
// reverse actually gives you the bottom n elements.
func _top(cnt map[int]int, n int, reverse bool) []int {
	counts := []int{}
	for _, count := range cnt {
		counts = append(counts, count)
	}

	slices.Sort(counts)
	if reverse {
		slices.Reverse(counts)
	}

	top_counts := counts[len(counts)-n:]

	var top_elements []int
	// Find the original key.
	for range n {
		for k, v := range cnt {
			// Assumes no two elements will have the same count
			if slices.Contains(top_counts, v) && !slices.Contains(top_elements, k) {
				top_elements = append(top_elements, k)
			}

		}
	}
	return top_elements
}

func main() {
	f, err := os.ReadFile("day01_input")
	if err != nil {
		panic("Couldn't read input file.")
	}
	s := string(f)
	nums := parse_input(s)
	cnt := counter(nums)
	top3 := top(cnt, 3)
	fmt.Print("top 3:", top3, " -> ")
	result := top3[0] * top3[1] * top3[2]
	fmt.Println(result)

	bot3 := bot(cnt, 3)
	fmt.Print("bot 3:", bot3, " -> ")
	result = bot3[0] * bot3[1] * bot3[2]
	fmt.Println(result)

}
