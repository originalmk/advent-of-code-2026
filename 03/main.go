package main

import (
	"bufio"
	"fmt"
	"os"
)

const tree = '#'
const empty = '.'

func main() {
	wMap := loadMapFromStdin()
	c := countSquares(wMap)
	fmt.Printf("%d\n", c)
}

func loadMapFromStrings(ss []string) [][]byte {
	result := make([][]byte, 0)
	for _, s := range ss {
		result = append(result, []byte(s))
	}
	return result
}

func loadMapFromStdin() [][]byte {
	sc := bufio.NewScanner(os.Stdin)
	ss := make([]string, 0)
	for sc.Scan() {
		ss = append(ss, sc.Text())
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	return loadMapFromStrings(ss)
}

func countSquares(worldMap [][]byte) int {
	width := len(worldMap[0])
	height := len(worldMap)
	c := 0

	for h := range height {
		for w := range width {
			maxSize := min(height-h-1, width-w-1)
			for s := 1; s <= maxSize; s++ {
				lt := worldMap[h][w]
				rt := worldMap[h][w+s]
				lb := worldMap[h+s][w]
				rb := worldMap[h+s][w+s]

				if lt == tree && rt == tree && lb == tree && rb == tree {
					c += 1
				}
			}
		}
	}

	return c
}
