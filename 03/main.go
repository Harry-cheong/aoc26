package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	// "strings"
)

func isCorner(i int, j int, n int, m int, grid []string) bool {
	if i >= 0 && i < n && j >= 0 && j < m {
		return grid[i][j] == '#'
	}
	return false
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	grid := []string{}

	for scanner.Scan() {
		grid = append(grid, scanner.Text())
	}

	n := len(grid[0])
	m := len(grid)

	// Part 1
	var hl, hh, vl, vh int;
	res1 := 0

	for d := 1; d < n; d++ {
		vl = 0
		vh = vl+d

		for ;vh < m; vh++ {
			hl=0
			hh=hl+d
			for ;hh < n; hh++ {
				if grid[hl][vl] == '#' && grid[hl][vh] == '#' && grid[hh][vl] == '#' && grid[hh][vh] == '#' {
					res1 += 1
				}
				hl++;
			}
			vl++;
		}
	}
	fmt.Println(res1)

	// Part 2
	/*
	Rotated Square
	for d = 3, a + b = 3
	a (i, j)
	b (i+a, j+b)
	c (i-b, j+a)
	d (i+a-b, j+b+a)
	*/
	res2 := 0
	var b int;
	for d := 1; d < n+1; d++ {
		for i := range n {
			for j := range m {
				for a := range d {
					b = d-a
					if isCorner(i, j, n, m, grid) && isCorner(i+a, j+b, n, m, grid) && isCorner(i-b, j+a, n, m, grid) && isCorner(i+a-b, j+b+a, n, m , grid) {
						res2++;
					}
				}
			}
		}
	}
	fmt.Println(res2)
	
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}