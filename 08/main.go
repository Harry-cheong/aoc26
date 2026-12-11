package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func reverse(s string, start int, end int) string {
	r := []rune(s[start:end])
	for i, j := 0, len(r)-1; j > i; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var seed string
	var start, length int
	i := 0

	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), " ")
		switch i {
		case 0:
			seed = parts[1]
		case 1:
			start, _ = strconv.Atoi(parts[2])
		case 2:
			length, _ = strconv.Atoi(parts[2])
		}
		i++
	}
	
	// Part 1
	i = 1
	temp := seed
	for len(temp) < start+length {
		temp = temp + reverse(temp, i-1, i-1+i)
		i += 1
	}
	res1 := temp[start-1 : start-1+length]
	fmt.Println(res1)

	// Part 2
	start += 100000000000000
	temp = seed
	steps := int(math.Ceil((-1 + math.Sqrt(float64(1+4*2*(start+length-len(seed))))) / 2))
	lower := (steps * (steps - 1)) / 2

	offset := start - (lower+len(seed))

	i = 1
	for len(temp) < steps*2 {
		temp = temp + reverse(temp, i-1, i-1+i)
		i += 1
	}
	
	res2 := reverse(temp, steps*2-offset-length, steps*2-offset)
	println(res2)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}
