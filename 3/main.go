package main

import (
	_ "embed"
	i "image"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func init() {
	input = strings.TrimSpace(input)
}

const tree = '#'

var (
	world, worldLen = strings.Split(input, "\n"), len(world)
	bound           = i.Rect(0, 0, worldLen, worldLen)
)

func main() {
	do := func(n int) (s int) {
		for y := range world {
			for x := range world[y] {
				s += solve(x, y, n)
			}
		}
		return
	}

	for k, v := range map[int]int{
		1: 1,
		2: bound.Dx() - 1,
	} {
		println(k, do(v))
	}
}

func solve(x, y, n int) (s int) {
	if world[y][x] != tree {
		return
	}
	for dy := 0; dy < n && y+dy < bound.Dx(); dy++ {
		for dx := 1; dx <= bound.Dx()-x; dx++ {
			p := []i.Point{
				{x + dx, y + dy},           // top r
				{x + dx - dy, y + dy + dx}, // bot r
				{x - dy, y + dx},           // bot l
			}
			switch {
			case
				outOfBounds(p),
				world[p[0].Y][p[0].X] != tree, // top right
				world[p[1].Y][p[1].X] != tree, // bottom right
				world[p[2].Y][p[2].X] != tree: // bottom left
				continue
			}
			s += 1
		}
	}
	return
}

func outOfBounds(s []i.Point) bool {
	return slices.ContainsFunc(slices.Concat(s), func(p i.Point) bool {
		return !p.In(bound)
	})
}
