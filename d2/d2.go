package d2

import (
	_ "embed"
	"strings"
)

//go:embed input.txt
var Input string

const SEQUENCE = "roygbv"
const SEQUENCE_LENGTH = len(SEQUENCE)

func Part1(lines []string) any {
	dist := 0
	for _, c := range []byte(lines[0]) {
		dist += distanceToNext(dist, c)
	}
	return dist
}

func Part2(lines []string) any {
	return maxDistance(lines[0])
}

func checkpointIndex(symbol byte) int {
	return strings.IndexByte(SEQUENCE, symbol)
}

func distanceToNext(current int, checkpoint byte) int {
	i := current % SEQUENCE_LENGTH
	next := checkpointIndex(checkpoint)

	if next < i {
		return SEQUENCE_LENGTH - i + next
	} else if next > i {
		return next - i
	} else {
		return SEQUENCE_LENGTH
	}
}

func maxDistance(instructions string) int {
	counts := make([]int, 6)
	dist := 0
	for _, c := range []byte(instructions) {
		counts[checkpointIndex(c)]++
	}
	for k := range SEQUENCE_LENGTH {
		i := (SEQUENCE_LENGTH - k) % SEQUENCE_LENGTH
		if counts[i] == 0 {
			continue
		}
		dist += distanceToNext(dist, SEQUENCE[i]) + (counts[i]-1)*SEQUENCE_LENGTH
	}
	return dist
}
