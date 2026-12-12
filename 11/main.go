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
	cur := 2026

	for scanner.Scan() {
		instruction = scanner.Text()
		args = strings.Split(instruction, " ")

		condition = true
		if len(args) > 5 {
			val, _ = strconv.Atoi(args[8])
			switch args[7] {
			case ">":
				condition = cur > val
			case "<":
				condition = cur < val
			}
		}

		if condition {
			val, err := strconv.Atoi(args[2])
			switch args[3] {
			case "-":
				if err == nil {
					cur = val - cur
				} else {
					val, _ := strconv.Atoi(args[4])
					cur -= val
				}
			case "+":
				if err == nil {
					cur = val + cur
				} else {
					val, _ := strconv.Atoi(args[4])
					cur += val
				}
			}
		}
	}

	fmt.Println(cur)

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}