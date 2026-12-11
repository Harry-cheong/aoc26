package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)


func main() {
	scanner := bufio.NewScanner(os.Stdin)
	grid := []string{}
	rows := 0
	cols := 0

	for scanner.Scan() {
		row := scanner.Text()
		grid = append(grid, row)
		cols = len(row)
		rows++
	}

	var c [4]int
	var t byte
	constraints := [][][4]int{} // T, R, B, L
	set := [][]int{}
	tiles := 0

	tpatterns := map[byte][4]int{
		'|': {1, 0, 1, 0},
		'-': {0, 1, 0, 1},
		'F': {0, 1, 1, 0},
		'7': {0, 0, 1, 1},
		'L': {1, 1, 0, 0},
		'J': {1, 0, 0, 1},
	}

	// Initialise Constraints
	for row := range rows {
		rowc := [][4]int{}
		rowset := []int{}

		for col := range cols {
			c = [4]int{-1, -1, -1, -1}
			if row == 0 { // Top Row
				c[0] = 0 
			}
			if row == rows-1 { // End Row
				c[2] = 0
			}
			if col == 0 { // First Col
				c[3] = 0
			}
			if col == cols-1 { // Last Col
				c[1] = 0
			}

			// Presets
			t = grid[row][col]

			if t == '.' {
				rowset = append(rowset, 0)
			} else {
				rowset = append(rowset, 1)
				c = tpatterns[t]
				tiles++
			}
			rowc = append(rowc, c)
		}
		constraints = append(constraints, rowc)
		set = append(set, rowset)
	}

	patterns := map[[4]int]byte{
		{1, 0, 1, 0}: '|',
		{0, 1, 0, 1}: '-',
		{0, 1, 1, 0}: 'F',
		{0, 0, 1, 1}: '7',
		{1, 1, 0, 0}: 'L',
		{1, 0, 0, 1}: 'J',
	}

	prev := 0
	var directions = [4][2]int{{0, -1},{1, 0},{0, 1},{-1, 0}} // T, R, B, L
	for tiles != prev {
		prev = tiles

		for row := range rows {
			for col := range cols {
				if set[row][col] == 1 {
					continue
				}

				c := constraints[row][col]

				for dir, direction := range directions {
					dc, dr := direction[0], direction[1]
					nc, nr := col + dc, row + dr
					if nc >= 0 && nc < cols && nr >= 0 && nr < rows {
						if dir == 0 && constraints[nr][nc][2] == 1 { // Top Cell
							c[0] = 1
						} else if dir == 1 && constraints[nr][nc][3] == 1 { // Right Cell
							c[1] = 1
						} else if dir == 2 && constraints[nr][nc][0] == 1 { // Bottom Cell
							c[2] = 1
						} else if dir == 3 && constraints[nr][nc][1] == 1 { // Left Cell
							c[3] = 1
						}

						if dir == 0 && constraints[nr][nc][2] == 0 { // Top Cell
							c[0] = 0
						} else if dir == 1 && constraints[nr][nc][3] == 0 { // Right Cell
							c[1] = 0
						} else if dir == 2 && constraints[nr][nc][0] == 0 { // Bottom Cell
							c[2] = 0
						} else if dir == 3 && constraints[nr][nc][1] == 0 { // Left Cell
							c[3] = 0
						}
					}
				}

				// Match constraints to tile
				n1 := 0
				n0 := 0
				for _, dirc := range c {
					switch dirc {
					case 0:
						n0++
					case 1:
						n1++
					}
				}

				if n0 == 2 {
					for i, dirc := range c {
						if dirc != 0 {
							c[i] = 1
						}
					}
					set[row][col] = 1
					nt := patterns[c]
					grid[row] = grid[row][:col] + string(nt) + grid[row][col+1:]
					tiles++

				} else if n1 == 2 {
					for i, dirc := range c {
						if dirc != 1 {
							c[i] = 0
						}
					}
					set[row][col] = 1
					nt := patterns[c]
					grid[row] = grid[row][:col] + string(nt) + grid[row][col+1:]
					tiles++
				}
				constraints[row][col] = c
			}
		}
	}

	tileCost := map[byte]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	// Calculate Operation
	res1 := 0
	dots := 0
	for row := range rows {
		for col := range cols {
			if _, ok := tileCost[grid[row][col]]; ok {
				res1 += tileCost[grid[row][col]]*(row+col*1000+1)
				dots++
			}
		}
	}
	fmt.Println(res1)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}