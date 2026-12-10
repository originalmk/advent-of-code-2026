package main

import (
	"fmt"
	"testing"
)

func TestSingles(t *testing.T) {
	strMaps := [][]string{
		{
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		},
		{
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		},
	}
	for i, sm := range strMaps {
		t.Run(fmt.Sprintf("test case %d", i), func(t *testing.T) {
			m := loadMapFromStrings(sm)
			c := countSquares(m, false)
			if c != 1 {
				t.Errorf("expected count to be 1, but was %d", c)
			}
		})
	}
}
