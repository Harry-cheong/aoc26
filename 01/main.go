package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	h := map[int]int{}

	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		h[num]++
	}

	fh := make(map[int][]int)
	highF := 0

	for key, value := range h {
		fh[value] = append(fh[value], key)
		if value > highF {
			highF = value
		}
	}

	res1 := 1
	i := 0

	for i < 3 {
		value, ok := fh[highF]
		if ok {
			for _, v := range value {
				res1 *= v
			}
			i += len(value)
		}
		highF--
	}

	i = 0
	lowF := 1
	res2 := 1

	for i < 3 {
		value, ok := fh[lowF]

		if ok {
			for _, v := range value {
				res2 *= v
			}
			i += len(value)
		}
		lowF += 1
	}

	fmt.Println(res1)
	fmt.Println(res2)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
