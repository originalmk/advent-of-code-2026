package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	counts := make(map[int]int)
	for sc.Scan() {
		numStr := sc.Text()
		num, err := strconv.Atoi(numStr)
		if err != nil {
			panic(err)
		}
		_, ok := counts[num]
		if !ok {
			counts[num] = 0
		}
		counts[num] += 1

	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	k := slices.Collect(maps.Keys(counts))
	// Reversed the condition to sort in descending order.
	slices.SortFunc(k, func(a int, b int) int {
		return counts[b] - counts[a]
	})
	fmt.Println(k[0] * k[1] * k[2])
	li := len(k) - 1
	fmt.Println(k[li] * k[li-1] * k[li-2])
}
