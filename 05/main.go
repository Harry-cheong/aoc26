package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"strconv"
	"maps"
	"slices"
)

func bksp(x int) int {
	if x < 10 {
		return 0
	}
	return x/10
}

func oct(x int) int {
	bases := []int{}
	pow := 0
	base8 := 0

	for 1<<(3*pow) <= x {
		bases = append(bases, 1<<(3*pow))
		pow++
	}
	var j int
	for i := len(bases)-1; i>=0; i-- {
		j = 0
		for bases[i] * j <= x {
			j++;
		}
		x -= bases[i] * (j-1)
		base8 = base8 * 10 + (j-1)
	}
	return base8
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var opstr []string

	for scanner.Scan() {
		opstr = strings.Split(strings.ReplaceAll(strings.ReplaceAll(scanner.Text(), "[", ""), "]", ""), " ")
	}

	ops := []func(int) int {}

	for _, str := range opstr {
		switch {
		case str == "bksp":
			ops = append(ops, bksp)
		
		case strings.HasPrefix(str, "*"):
			y, _ := strconv.Atoi(strings.Replace(str, "*", "", 1)) 
			ops = append(ops, func(x int) int {
				return x * y})
		
		case str == "oct":
			ops = append(ops, oct)
		
		case strings.Contains(str, "->"):
			ops = append(ops, func(x int) int {
				vals := strings.Split(str, "->")
				xstr := fmt.Sprint(x)
				nx, _ := strconv.Atoi(strings.ReplaceAll(xstr, vals[0], vals[1]))
				
				return nx
			})
		
		case strings.Contains(str, "/"):
			str = strings.Replace(str, "/", "", 1)
			divisor, _ := strconv.Atoi(str)
			ops = append(ops, func(x int) int {
				return x / divisor
			})
		
		default:
			val, _ := strconv.Atoi(str) 
			ops = append(ops, func(x int) int {
				return x * 10 + val;
			})
		}
	}

	// Part 1
	set := map[int]bool{}
	set[0] = true

	for range(3) {
		keys := slices.Collect(maps.Keys(set))
		for _, key := range keys {
			for _, op := range ops {
				set[op(key)] = true
			}
		}
	}

	res1 := 0
	for _, val := range slices.Collect(maps.Keys(set)) {
		res1 += val
	}
	fmt.Println(res1)

	// Part 2
	mset := map[int]bool{}
	mset[0] = true

	var opres int
	psize := 0

	for len(mset) != psize {
		keys := slices.Collect(maps.Keys(mset))
		psize = len(mset)
		for _, key := range keys {
			for _, op := range ops {
				opres = op(key)
				if opres <= 9999 {
					mset[op(key)] = true
				}
			}
		}
	}

	res2 := 0
	for _, val := range slices.Collect(maps.Keys(mset)) {
		res2 += val
	}
	fmt.Println(res2)


	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}