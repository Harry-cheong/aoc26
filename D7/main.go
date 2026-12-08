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

func parseCoord(a string) Point {
	coord := strings.Split(a, ",")
	x, _ := strconv.ParseFloat(coord[0], 64)
	y, _ := strconv.ParseFloat(coord[1], 64)
	return Point{x, y}
}

// Points Struct
type Point struct {
	x, y float64
}

func (p Point) Add(q Point) Point {
	return Point{p.x + q.x, p.y + q.y}
}

func (p Point) Subtract(q Point) Point {
	return Point{p.x - q.x, p.y - q.y}
}

func (p Point) Half() Point {
	return Point{p.x / 2, p.y / 2}
}

func (p Point) Double() Point {
	return Point{p.x * 2, p.y * 2}
}

// Linear Eqn Struct
type LEqn struct {
	a float64
	c Point
}

func (l LEqn) Add(q any) LEqn {
	switch v := q.(type) {
	case LEqn:
		return LEqn{l.a + v.a, l.c.Add(v.c)}
	case Point:
		return LEqn{l.a, l.c.Add(v)}
	default:
		panic(fmt.Sprintf("LEqn.Add: unsupported type %T", q))
	}
}

func (l LEqn) Subtract(q any) LEqn {
	switch v := q.(type) {
	case LEqn:
		return LEqn{l.a - v.a, l.c.Subtract(v.c)}
	case Point:
		return LEqn{l.a, l.c.Subtract(v)}
	default:
		panic(fmt.Sprintf("LEqn.Add: unsupported type %T", q))
	}
}

func (l LEqn) Half() LEqn {
	return LEqn{l.a / 2, l.c.Half()}
}

func (l LEqn) Double() LEqn {
	return LEqn{l.a * 2, l.c.Double()}
}

func (l LEqn) Subx(p Point) Point {
	return Point{p.x*l.a + l.c.x, p.y*l.a + l.c.y}
}

func (l LEqn) Solvex(p Point) Point {
	return Point{(p.x - l.c.x) / l.a, (p.y - l.c.y) / l.a}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	coords := map[string]Point{}
	var instructions [][4]string

	var a, b, c string

	for scanner.Scan() {
		instruction := scanner.Text()
		parsed := strings.Split(instruction, " ")
		switch {
		case len(parsed) == 4: // A is at 10606,13707
			coords[parsed[0]] = parseCoord(parsed[3])
		case len(parsed) == 5: // C is -91,+60 from D
			a, b, c = parsed[0], parsed[2], parsed[4]
			instructions = append(instructions, [4]string{"d", a, b, c})
		case len(parsed) == 6: // D is between E and B
			a, b, c = parsed[0], parsed[3], parsed[5]
			instructions = append(instructions, [4]string{"b", a, b, c})
		}
	}

	// Part 1: Greedy
	prev := 0
	for len(instructions) != prev {
		prev = len(instructions)
		for i := len(instructions) - 1; i >= 0; i-- {
			instruction := instructions[i]
			op, a, b, c := instruction[0], instruction[1], instruction[2], instruction[3]
			if op == "d" {
				_, aok := coords[a]
				_, cok := coords[c]
				if !aok && !cok {
					continue
				}
				d := parseCoord(b)
				if aok && !cok {
					coords[c] = coords[a].Subtract(d)
				} else if !aok && cok {
					coords[a] = coords[c].Add(d)
				}
				instructions = slices.Delete(instructions, i, i+1)
			} else {
				_, aok := coords[a]
				_, bok := coords[b]
				_, cok := coords[c]
				exists := [3]bool{aok, bok, cok}
				nexist := 0
				for _, exist := range exists {
					if exist {
						nexist++
					}
				}
				switch nexist {
				case 3:
					instructions = slices.Delete(instructions, i, i+1)
				case 2:
					if !exists[0] {
						coords[a] = coords[b].Add(coords[c]).Half()
					} else if !exists[1] {
						coords[b] = coords[a].Double().Subtract(coords[c])
					} else {
						coords[c] = coords[a].Double().Subtract(coords[b])
					}
					instructions = slices.Delete(instructions, i, i+1)
				}
			}
		}
	}
	fmt.Println(coords["SHOVEL"])
	fmt.Println(prev)

	// Part 2
	starts := map[string]bool{}

	for _, instruction := range instructions {
		op, a, _, c := instruction[0], instruction[1], instruction[2], instruction[3]
		if op == "d" {
			starts[a] = true
			starts[c] = true
		}
	}

	prev = 0
	tmpInstructions := slices.Clone(instructions)

	var eqs map[string]LEqn
	var x Point

	for prev != len(instructions) {
		tmpInstructions = slices.Clone(instructions)

		// Seed eqns with constants
		eqs = map[string]LEqn{}
		for p, coord := range coords {
			eqs[p] = LEqn{0, coord}
		}

		start := slices.Collect(maps.Keys(starts))[0]
		eqs[start] = LEqn{1, Point{0, 0}}
		
		last := 0
		for last != len(eqs) {
			last = len(eqs)
			for i := len(tmpInstructions) - 1; i >= 0; i-- {
				instruction := tmpInstructions[i]
				op, a, b, c := instruction[0], instruction[1], instruction[2], instruction[3]

				if op == "d" {
					_, aok := eqs[a]
					_, cok := eqs[c]
					if !aok && !cok {
						continue
					}

					d := parseCoord(b)
					if aok && !cok {
						eqs[c] = eqs[a].Subtract(d)
					} else if !aok && cok {
						eqs[a] = eqs[c].Add(d)
					}
					tmpInstructions = slices.Delete(tmpInstructions, i, i+1)
				} else {
					_, aok := eqs[a]
					_, bok := eqs[b]
					_, cok := eqs[c]
					exists := [3]bool{aok, bok, cok}
					nexist := 0
					for _, exist := range exists {
						if exist {
							nexist++
						}
					}
					switch nexist {
					case 3:
						tmpInstructions = slices.Delete(tmpInstructions, i, i+1)
					case 2:
						if !exists[0] {
							eqs[a] = eqs[b].Add(eqs[c]).Half()
						} else if !exists[1] {
							eqs[b] = eqs[a].Double().Subtract(eqs[c])
						} else {
							eqs[c] = eqs[a].Double().Subtract(eqs[b])
						}
						tmpInstructions = slices.Delete(tmpInstructions, i, i+1)
					}
				}
			}
		}

		// fmt.Println(eqs)
		solved := false
		for key, eq := range eqs {
			if eq.a == 0 {
				continue
			}
			if _, ok := coords[key]; ok {
				x = eq.Solvex(coords[key])
				solved = true
				break
			}
		}
		
		if solved {
			fmt.Println(x)
			instructions = tmpInstructions
			break
		}
		
	}
	fmt.Println(eqs)

	// fmt.Println(coords["X"])

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
