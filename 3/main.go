package main

import (
	_ "embed"
	i "image"
	"slices"
	"strings"
)

func init() {
	input = strings.TrimSpace(input)
}

var (
	//go:embed input.txt
	input         string
	tree          byte = '#'
	world, wl          = strings.Split(input, "\n"), len(world)
	bound, voided      = i.Rect(0, 0, wl, wl), func(p i.Point) bool { return !p.In(bound) }

	solve = func(x, y, n int) (s int) {
		if world[y][x] != tree {
			return
		}
		for dy, dx := 0, 1; dy < min(n, wl-y); dy, dx = dy+dx/(wl-x), dx%(wl-x)+1 {
			p := []i.Point{
				{x + dx, y + dy},           // top r
				{x + dx - dy, y + dy + dx}, // bot r
				{x - dy, y + dx},           // bot l
			}
			switch {
			case
				slices.ContainsFunc(p, voided), // out of bounds (void)
				world[p[0].Y][p[0].X] != tree,  // top right
				world[p[1].Y][p[1].X] != tree,  // bottom right
				world[p[2].Y][p[2].X] != tree:  // bottom left
				continue
			}
			s += 1 // ok!
		}
		return
	}
	do = func(n int) (s int) {
		for k := range wl * wl {
			s += solve(k%wl, k/wl, n)
		}
		return
	}
)

func main() {
	println("1:", do(1))    // 352
	println("2:", do(wl-1)) // 1794
}
