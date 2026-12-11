package main

import (
	"fmt"
	"log"
	"bufio"
	"os"
	"maps"
	"math"
)
type Point struct {
	x, y int;
}

func (p Point) Add(q Point) Point {
	return Point{p.x + q.x, p.y + q.y}
}

func bfs(start Point, board []string, shelters int, shelter_distance map[Point]int) {
	n := len(board)
	m := len(board[0])

	q := []Point{}
	q = append(q, start)
	visited := map[Point]bool{}
	directions := []Point{{0, -1}, {0, 1}, {1, 0}, {-1, 0}}
	visited_shelters := 0

	d := -1

	for len(q) > 0 {
		// fmt.Println(q)
		i := len(q)
		d++
		
		for range i {
			cur := q[:1][0]
			q = q[1:]
			visited[cur] = true
			if board[cur.y][cur.x] == 'S' {
				visited_shelters++
				shelter_distance[cur] = d
			}
			if visited_shelters == shelters {
				return
			}

			for _, dp := range directions {
				np := cur.Add(dp)

				if np.x >= 0 && np.x < m && np.y >= 0 && np.y < n {
					if board[np.y][np.x] == '.' || board[np.y][np.x] == 'S' || board[np.y][np.x] == '@' {
						if !visited[np] {
							q = append(q, np)
						}
					}
				}
			}
		}
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var board []string
	games := [][]string{}

	for scanner.Scan() {
		if scanner.Text() == "" {
			games = append(games, board)
			board = []string{}
		} else {
			board = append(board, scanner.Text())
		}
	}
	games = append(games, board)
	
	res1 := float64(1)
	for _, game := range games {
		nshelters := 0
		shelter_distance := map[Point]int{}
		nrobots := 0
		robots := []Point{}

		for i, row := range game {
			for j, cell := range row {
				if cell == 'S' {
					nshelters++
					shelter_distance[Point{j, i}] = -1
				}
				if cell == '@' {
					nrobots++
					robots = append(robots, Point{j, i})
				}
			}
		}

		r_distances := []map[Point]int{}
		for _, robot := range robots {
			sd := maps.Clone(shelter_distance)
			bfs(robot, game, nshelters, sd)
			r_distances = append(r_distances, sd)
		}

		var min_distance func(int, float64) float64
		visited_shelters := map[Point]bool{}
		
		min_distance = func(i int, cur float64) float64 {
			if i == nrobots {
				return 0
			}
			shortest := float64(math.MaxInt)

			for shelter, distance := range r_distances[i] {
				if distance != -1 && !visited_shelters[shelter] {
					visited_shelters[shelter] = true
					tmp := min_distance(i+1, 0)+float64(distance)
					shortest = math.Min(shortest, tmp)
					visited_shelters[shelter] = false
				}
			}
			return shortest + cur
		}
		region := min_distance(0, 0)
		res1 *= region
	}
	fmt.Println(int(res1))

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}