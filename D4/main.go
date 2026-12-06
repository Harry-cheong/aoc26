package main

import (
	"bufio"
	"log"
	"os"
	"fmt"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	res1 := 0
	var whole string
	var bar string
	var n int

	for scanner.Scan() {

		// Part 1
		bar = scanner.Text()
		n = len(bar)

		for i := 1; i < n+1; i++ {
			ptn := []byte(bar[:i])
			ok := true
			
			for j := range len(bar) {
				c, p := bar[j], ptn[j%i]
				if p == '?' && c != '?' {
					ptn[j%i] = c
				} else if c != '?' && c != p {
					ok = false
					break
				}
			}
			if ok {
				res1 += i
				break
			}
		}

		whole += bar
	}
	fmt.Println(res1)

	// Part 2
	res2 := 0
	n = len(whole)
	
	for i := 1; i < n+1; i++ {
		ptn := []byte(whole[:i])
		ok := true
		
		for j := range len(whole) {
			c, p := whole[j], ptn[j%i]
			if p == '?' && c != '?' {
				ptn[j%i] = c
			} else if c != '?' && c != p {
				ok = false
				break
			}
		}
		if ok {
			res2 += i
			break
		}
	}
	fmt.Println(res2)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}