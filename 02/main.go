package main

import (
	"bufio"
	"fmt"
	"os"
)

var cmap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	hasLine := sc.Scan()
	if !hasLine {
		panic("no line")
	}
	line := sc.Text()
	pos := 'r'
	fullDist := 0
	for _, c := range line {
		fullDist += dist(cmap[pos], cmap[c])
		pos = c
	}
	fmt.Println(fullDist)
	// Tests:
	//fmt.Println("r -> r", dist(cmap['r'], cmap['r']))
	//fmt.Println("r -> o", dist(cmap['r'], cmap['o']))
	//fmt.Println("o -> r", dist(cmap['o'], cmap['r']))
}

func dist(src int, dest int) int {
	if src == dest {
		return 6
	}
	result := (dest - src) % 6
	if result < 0 {
		result += 6
	}
	return result
}
