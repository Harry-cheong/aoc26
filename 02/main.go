package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	var instructions string
	for scanner.Scan() {
		instructions = scanner.Text()
	}
	// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)

	pos := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}
	cur := 'r'
	res1 := 0

	for _, v := range instructions {
		cp, _ := pos[cur]
		np, _ := pos[v]

		if cp == np {
			res1 += 6
		} else if np > cp {
			res1 += np - cp
			cur = v
		} else {
			res1 += 6 - cp + np
			cur = v
		}
	}
	fmt.Println(res1)

	h := map[rune]int{}

	for _, v := range instructions {
		h[v]++
	}

	cur = 'r'
	res2 := 0
	freq, ok := h[cur]
	if ok {
		res2 += freq * 6
		delete(h, cur)
	}

	for len(h) > 0 {
		d := 0
		cp := pos[cur]

		for key := range h {
			kp := pos[key]
			nd := 0

			if kp > cp {
				nd = kp - cp
			} else {
				nd = 6 - cp + kp
			}
			if nd > d {
				d = nd
				cur = key
			}
		}
		res2 += d
		res2 += (h[cur] - 1) * 6
		delete(h, cur)
	}

	fmt.Printf("\n")
	fmt.Println(res2)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
