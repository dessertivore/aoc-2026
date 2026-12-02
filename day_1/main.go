package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"aoc-2026/utils"
)

func main() {
	in := utils.GetInput("2026", "1")
	fmt.Println(Part1(in, 3))
}

func Part1(input string, to_multiply int) int {
	byLine := strings.Split(input, "\n")

	counter := make(map[int]int)
	for _, numAsString := range byLine {
		if numAsString == "" {
			continue
		}
		numAsNum, err := strconv.Atoi(numAsString)
		if err != nil {
			fmt.Println(err)
		}
		counter[numAsNum]++
	}
	keys := slices.SortedFunc(maps.Keys(counter), func(a, b int) int {
		return cmp.Compare(counter[b], counter[a]) // descending
	})
	fmt.Println("Top 3 nums were", keys[:3])
	var output int
	for idx, item := range keys {
		if idx >= to_multiply {
			return output
		}
		if idx == 0 {
			output = item
		} else {
			output = output * item
		}

	}
	return output
}
