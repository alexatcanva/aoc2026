package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimSpace(input)
}

func main() {
	var (
		f      func([]string, int) int
		atoi   = func(s string) (i int) { i, _ = strconv.Atoi(s); return }
		counts = map[string]int{}
	)

	for k := range strings.SplitSeq(input, "\n") {
		counts[k] += 1
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(counts[a], counts[b])
	})

	f = func(s []string, acc int) int {
		if len(s) > 0 {
			return f(s[1:], acc*atoi(s[0]))
		}
		return acc
	}

	fmt.Printf("%#v\n", f(keys[len(keys)-3:], 1)) // part 1
	fmt.Printf("%#v\n", f(keys[0:3], 1))          // part 2
}
