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
	c := countSquares(wMap, true)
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

func countSquares(worldMap [][]byte, rotations bool) int {
	width := len(worldMap[0])
	height := len(worldMap)
	c := 0

	s := 1
outer:
	for {
		r := 0
		for {
			yMin, yMax, xMin, xMax := searchArea(height, width, s, r)
			if isEmptyArea(yMin, yMax, xMin, xMax) {
				if r == 0 {
					break outer
				}
				break
			}
			for h := yMin; h < yMax; h++ {
				for w := xMin; w < xMax; w++ {
					if isSquare(worldMap, h, w, s, r) {
						c += 1
					}
				}
			}
			if !rotations {
				break
			}
			r += 1
		}
		s += 1
	}

	return c
}

/*
The rotation means how far down y is with respect to x.
For no rotation x and y0 are adjacent vertices. For rotation of 1 -> x and y1 and so on.

x..y0
...y1
...y2
...y3

If we move this one vertex down, we also need to shift other vertices like if we put
a "triangle" on the right side or bottom and left. So if we move to y1, then we need
to shift third vertex one left and one down and forth one left and one up.

..;#;;;;;;.. <- triangle of size  7 x 1
..;......#..
..;......;..
..;......;..
..;......;..
..;......;..
..#......;..
..;;;;;;#;..
............
............
............
............

So now the bounds. For rotation r we go r down and r left.
*/

func searchArea(
	height int, width int, size int, rotation int,
) (yMin int, yMax int, xMin int, xMax int) {
	yMin = 0
	// If we go r left, then we need to start at least at r.
	xMin = rotation
	// If we go r down, then we have to make space for it.
	yMax = height - size - rotation
	xMax = width - size

	return
}

func isEmptyArea(yMin int, yMax int, xMin int, xMax int) bool {
	return (yMax-yMin <= 0) && (xMax-xMin <= 0)
}

// s is size, r is rotation.
func isSquare(
	worldMap [][]byte, y int, x int, s int, r int,
) bool {
	lt := worldMap[y][x]
	rt := worldMap[y+r][x+s]
	rb := worldMap[y+s+r][x+s-r]
	lb := worldMap[y+s][x-r]
	return lt == tree && rt == tree && lb == tree && rb == tree

}
