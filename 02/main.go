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

var cmapr = map[int]rune{
	0: 'r',
	1: 'o',
	2: 'y',
	3: 'g',
	4: 'b',
	5: 'v',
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
	counts, allCount := count(line)
	pos = 'r'
	fullDist = 0
	for allCount != 0 {
		if counts[pos] > 0 {
			counts[pos] -= 1
			fullDist += dist(cmap[pos], cmap[pos])
			allCount -= 1
		} else {
			prevPos := pos
			for counts[pos] == 0 {
				pos = prevFurthest(pos)
			}
			fullDist += dist(cmap[prevPos], cmap[pos])
			counts[pos] -= 1
			allCount -= 1
		}
	}
	fmt.Println(fullDist)
	// Tests:
	//fmt.Println("r -> r", dist(cmap['r'], cmap['r']))
	//fmt.Println("r -> o", dist(cmap['r'], cmap['o']))
	//fmt.Println("o -> r", dist(cmap['o'], cmap['r']))
}

func prevFurthest(pos rune) rune {
	posInt := cmap[pos]
	furthestInt := mod(posInt-1, 6)
	return cmapr[furthestInt]
}

func count(line string) (map[rune]int, int) {
	result := make(map[rune]int)
	all := 0
	for _, c := range line {
		_, ok := result[c]
		if !ok {
			result[c] = 0
		}
		result[c] += 1
		all += 1
	}
	return result, all
}

func dist(src int, dest int) int {
	if src == dest {
		return 6
	}
	return mod(dest-src, 6)
}

func mod(a, b int) int {
	r := a % b
	if r < 0 {
		r += b
	}
	return r
}
