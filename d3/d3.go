package d3

import (
	_ "embed"
)

//go:embed input.txt
var Input string

func Part1(lines []string) any {
	height := len(lines)
	width := len(lines[0])
	treeCount := 0
	for y, line := range lines {
		for x, c := range line {
			if c != '#' {
				continue
			}

			minSide := min(height-y-1, width-x-1)

			for i := 1; i <= minSide; i++ {
				if lines[y+i][x+i] == '#' && lines[y+i][x] == '#' && lines[y][x+i] == '#' {
					treeCount++
				}
			}
		}
	}
	return treeCount
}

func Part2(lines []string) any {
	type Point struct {
		x, y int
	}

	var pts []Point
	for y, row := range lines {
		for x, c := range row {
			if c == '#' {
				pts = append(pts, Point{x, y})
			}
		}
	}

	h, w := len(lines), len(lines[0])

	treeCount := 0
	for i, p1 := range pts {
		for _, p2 := range pts[i+1:] {
			dx, dy := p2.x-p1.x, p2.y-p1.y
			if dx <= 0 {
				continue
			}
			if p1.x-dy < 0 || p2.x-dy >= w || p2.y+dx >= h {
				continue
			}
			if lines[p2.y+dx][p2.x-dy] == '#' && lines[p1.y+dx][p1.x-dy] == '#' {
				treeCount++
			}
		}
	}

	return treeCount
}
