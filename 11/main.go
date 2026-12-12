package main

import (
	"fmt"
	"log"
	"os"
	"bufio"
	"strings"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var condition bool
	var instruction string
	var args []string
	var val int
	res1 := 2026

	var instructions []string

	// Part 1
	for scanner.Scan() {
		instruction = scanner.Text()
		instructions = append(instructions, instruction)
		args = strings.Split(instruction, " ")

		condition = true
		if len(args) > 5 {
			val, _ = strconv.Atoi(args[8])
			switch args[7] {
			case ">":
				condition = res1 > val
			case "<":
				condition = res1 < val
			}
		}

		if condition {
			val, err := strconv.Atoi(args[2])
			switch args[3] {
			case "-":
				if err == nil {
					res1 = val - res1
				} else {
					val, _ := strconv.Atoi(args[4])
					res1 -= val
				}
			case "+":
				if err == nil {
					res1 = val + res1
				} else {
					val, _ := strconv.Atoi(args[4])
					res1 += val
				}
			}
		}
	}

	fmt.Println(res1)

	locs := []int{2026}

	// Part 2
	for i := len(instructions)-1; i>=0; i-- {
		args = strings.Split(instructions[i], " ")
		
		op := args[3]
		var isConditionTrue func(int) bool

		isConditionTrue = func(x int) bool {
			return true
		}

		if len(args) > 5 {
			val, _ = strconv.Atoi(args[8])
			switch args[7] {
			case ">":
				isConditionTrue = func(x int) bool {
					return x > val
				}
			case "<":
				isConditionTrue = func(x int) bool {
					return x < val
				}
			}
		}

		tmp := []int{}

		val, err := strconv.Atoi(args[2])

		if err == nil {
			for i := range len(locs) {
				
				if !isConditionTrue(locs[i]) {
					tmp = append(tmp, locs[i])
				}

				if op == "+" && isConditionTrue(locs[i]-val){
					tmp = append(tmp, locs[i]-val)
				} else if op == "-" && isConditionTrue((locs[i]-val)*-1) {
					tmp = append(tmp, (locs[i]-val)*-1)
				}
			}
		} else {
			val, _ = strconv.Atoi(args[4])
			for i := range len(locs) {
				if !isConditionTrue(locs[i]) {
					tmp = append(tmp, locs[i])
				}

				if op == "+" && isConditionTrue(locs[i]-val) {
					tmp = append(tmp, locs[i]-val)

				} else if op == "-" && isConditionTrue(locs[i] + val){
					tmp = append(tmp, locs[i]+val)
				}
			}
		}
		locs = tmp
		fmt.Println(i, len(locs))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}