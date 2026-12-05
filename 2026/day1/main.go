package main

import (
	aoc "aoc/common"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

func findFreqs(input []int) map[int]int {
	freqs := map[int]int{}
	for _, v := range input {
		if _, ok := freqs[v]; !ok {
			freqs[v] = 1
		} else {
			freqs[v]++
		}
	}
	return freqs
}

func toArrayByFreqMap(input map[int]int) []int {
	ret := slices.Collect(maps.Keys(input))
	slices.SortFunc(ret, func(a int, b int) int {
		return cmp.Compare(input[b], input[a])
	})
	return ret
}

func toIDs(input []string) []int {
	ret := []int{}
	for _, v := range input {
		num, err := strconv.Atoi(v)
		if err != nil {
			num = 0
		}
		ret = append(ret, num)
	}
	return ret
}

func answer1(input []int) int {
	return input[0] * input[1] * input[2]
}

func answer2(input []int) int {
	length := len(input) - 1
	return input[length] * input[length-1] * input[length-2]
}

func main() {
	freqs := findFreqs(toIDs(aoc.ReadFile("input.txt")))
	ordered := toArrayByFreqMap(freqs)
	fmt.Println("Answer 1 = ", answer1(ordered))
	fmt.Println("Answer 2 = ", answer2(ordered))
}
