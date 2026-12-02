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
	fmt.Println(Part1(in, 3, false))

	fmt.Println(Part1(in, 3, true))
}

func Part1(input string, to_multiply int, reverse_sort bool) int {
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
	var keys []int
	if reverse_sort {
		keys = slices.SortedFunc(maps.Keys(counter), func(a, b int) int {
			return cmp.Compare(counter[a], counter[b]) // ascending
		})
	} else {
		keys = slices.SortedFunc(maps.Keys(counter), func(a, b int) int {
			return cmp.Compare(counter[b], counter[a]) // descending
		})
	}
	fmt.Println("Top nums were", keys[:min(3, len(keys))])
	output := 1
	for _, item := range keys[:to_multiply] {
		output *= item
	}
	return output
}
