package main

import (
	"aoc2026/util"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const day = 1

func parse(input string) map[string]int {
	lines := strings.Split(input, "\n")

	var counts = make(map[string]int)

	for _, line := range lines {
		if line == "" {
			continue
		}

		if i, ok := counts[line]; ok {
			counts[line] = i + 1
		} else {
			counts[line] = 1
		}
	}

	return counts
}

func getnumber(id string) int {
	var num, err = strconv.Atoi(id)
	if err != nil {
		panic("could not parse input '" + id + "'")
	}
	return num
}

func Part1(input string) int {
	var counts = parse(input)

	keys := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Compare(counts[b], counts[a])
	})

	return getnumber(keys[0]) * getnumber(keys[1]) * getnumber(keys[2])
}

func Part2(input string) int {
	var counts = parse(input)

	keys := slices.SortedFunc(maps.Keys(counts), func(a, b string) int {
		return cmp.Compare(counts[a], counts[b])
	})

	return getnumber(keys[0]) * getnumber(keys[1]) * getnumber(keys[2])
}

func main() {
	fmt.Printf("running day %d\n", day)
	input := util.ReadInput(day)
	util.TimedRun(1, Part1, input)
	util.TimedRun(2, Part2, input)
}
