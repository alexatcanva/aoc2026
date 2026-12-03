package main

import (
	"cmp"
	_ "embed"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimSpace(input)
}

func part1(program string) (dist int) {
	var (
		a, b  = 0, 0
		order = []rune("roygbv")
	)
	for _, w := range program {
		b = slices.Index(order, w)
		dist += b - a
		if b <= a {
			dist += len(order)
		}
		a = b
	}
	return
}

func part2(program string) int {
	var (
		sorted = []rune(program)
		// furthest from:
		// r -> v, v -> b, b -> g, etc...
		furthest = []rune("rvbgyo")
	)
	slices.SortFunc(sorted, func(a, b rune) int {
		ai, bi := slices.Index(furthest, a), slices.Index(furthest, b)
		return cmp.Compare(ai, bi)
	})
	return part1(string(sorted))
}

func main() {
	println(part1(input)) // part 1
	println(part2(input)) // part 2
}
