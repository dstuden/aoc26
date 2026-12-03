package d1

import (
	"cmp"
	_ "embed"
	"slices"
	"strconv"
)

//go:embed input.txt
var Input string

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

func sortedEntries(lines []string) []entry {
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
	return entries
}

func Part1(lines []string) any {
	return product(sortedEntries(lines)[:3])
}

func Part2(lines []string) any {
	entries := sortedEntries(lines)
	return product(entries[len(entries)-3:])
}
