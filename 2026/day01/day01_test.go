package main

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`
	nums := parse_input(input)
	inv_cnt := counter(nums)
	fmt.Println(inv_cnt)
	top3 := top(inv_cnt, 3)
	fmt.Println(top3)
	result := top3[0] * top3[1] * top3[2]
	correct := 186276
	if result != correct {
		t.Error("Result {} != {}", result, correct)
	}

	fmt.Println(input)
}
