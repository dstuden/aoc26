package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	util "github.com/dstuden/aoc"
)

type entry struct {
	id    int
	count int
}

func product(entries []entry) int {
	p := 1
	for _, e := range entries {
		p *= e.id
	}
	return p
}

func main() {
	lines, err := util.ReadInput("input.txt")
	if err != nil {
		panic(err)
	}

	counts := make(map[int]int)
	for _, line := range lines {
		id, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	entries := make([]entry, 0, len(counts))
	for id, n := range counts {
		entries = append(entries, entry{id, n})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(a.id, b.id))
	})

	fmt.Println(product(entries[:3]))
	fmt.Println(product(entries[len(entries)-3:]))
}
