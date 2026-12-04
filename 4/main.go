package main

import (
	_ "embed"
	"strings"
)

func init() {
	input = strings.TrimSpace(input)
}

var (
	//go:embed input.txt
	input string
)

func main() {
}
