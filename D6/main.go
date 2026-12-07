package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func bfs(start int, graph map[int][]int) (int, map[int][]int, map[int]int) {
	visited := map[int]bool{}
	q := []int{start}
	var n int

	da := map[int]int{}
	d := 0
	layers := map[int][]int{}

	for len(q) > 0 {
		n = len(q)

		for range n {
			u := q[0]
			q = q[1:]
			if visited[u] {
				continue
			}
			visited[u] = true
			da[u] = d
			layers[d] = append(layers[d], u)

			for _, v := range graph[u] {
				if visited[v] {
					continue
				}
				q = append(q, v)
			}
		}
		d++
	}
	return d - 1, layers, da
}

func relpos(da int, db int, l int) (int, int) {
	x := (l + da - db) / 2
	y := da - x
	return x, y
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	graph := map[int][]int{}
	indegree := map[int]int{}
	var line string

	for scanner.Scan() {
		line = scanner.Text()
		parts := strings.Split(line, "-")
		u, _ := strconv.Atoi(parts[0])

		for _v := range strings.SplitSeq(parts[1], ",") {
			v, _ := strconv.Atoi(_v)
			graph[u] = append(graph[u], v)
			graph[v] = append(graph[v], u)
			indegree[u]++
			indegree[v]++
		}
	}

	corners := []int{}
	for key := range indegree {
		if indegree[key] == 2 {
			corners = append(corners, key)
		}
	}
	slices.Sort(corners)

	// Part 1: Peeling
	for len(indegree) > 1 {
		var outer []int
		for u, deg := range indegree {
			if deg == 2 || deg == 3 {
				outer = append(outer, u)
			}
		}

		for _, u := range outer {
			delete(indegree, u)
			for _, v := range graph[u] {
				_, ok := indegree[v]
				if ok {
					indegree[v]--
				}
			}
		}
	}
	res := slices.Collect(maps.Keys(indegree))[0]
	fmt.Println(res)

	// Part 2: BFS
	/*
		a -- b
		|	 |
		|	 |
		d -- c
	*/

	a := corners[0]
	depth, la, da := bfs(corners[0], graph)
	length := depth / 2

	c := la[depth][0]
	var b int

	for _, corner := range corners {
		if corner != c && corner != a {
			b = corner
			break
		}
	}
	_, _, db := bfs(b, graph)

	/*
	Given coords of 1 is (47, 30), coords of 2 is (29, 59) and coords of 3 is (56, 35), 
	let (r1_x, r1_y), (r2_x, r2_y) and (r3_x, r3_y) be their relative coordinates on our graph with respect to our corner a, b
	*/
	fixed := [3][2]int{{47, 30}, {29, 59}, {56, 35}}

	r1_x, r1_y := relpos(da[1], db[1], length)
	r2_x, r2_y := relpos(da[2], db[2], length)
	r3_x, r3_y := relpos(da[3], db[3], length)

	var tmp_r1_x, tmp_r1_y, tmp_r2_x, tmp_r2_y, tmp_r3_x, tmp_r3_y int
	var sx, tx, sy, ty int
	var swap int
	for swap = range 2 {
		if swap == 1 {
			tmp_r1_x, tmp_r1_y = r1_y, r1_x
			tmp_r2_x, tmp_r2_y = r2_y, r2_x
			tmp_r3_x, tmp_r3_y = r3_y, r3_x
		} else {
			tmp_r1_x, tmp_r1_y = r1_x, r1_y
			tmp_r2_x, tmp_r2_y = r2_x, r2_y
			tmp_r3_x, tmp_r3_y = r3_x, r3_y
		}

		sx = (fixed[0][0] - fixed[1][0]) / (tmp_r1_x - tmp_r2_x)

		if sx != 0 {
			tx = fixed[0][0] - sx*tmp_r1_x
		} else {
			tx = fixed[0][0] - tmp_r1_x
		}

		sy = (fixed[0][1] - fixed[1][1]) / (tmp_r1_y - tmp_r2_y)

		if sy != 0 {
			ty = fixed[0][1] - sy*tmp_r1_y
		} else {
			ty = fixed[0][1] - tmp_r1_y
		}

		if sx != 0 {
			tmp_r3_x *= sx
		}

		if sy != 0 {
			tmp_r3_y *= sy
		}

		if tmp_r3_x+tx == fixed[2][0] && tmp_r3_y+ty == fixed[2][1] {
			fmt.Println(">> Transformation found! <<")
			break
		}
	}

	r4_x, r4_y := relpos(da[2026], db[2026], length)

	if swap==1 {
		r4_x, r4_y = r4_y, r4_x
	}
	if sx != 0 {
		r4_x *= sx
	}

	if sy != 0 {
		r4_y *= sy
	}

	fmt.Println(tx+r4_x, ty+r4_y)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
