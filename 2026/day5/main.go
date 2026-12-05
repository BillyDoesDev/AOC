package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func push_button(screen string, op string) string {
	if op == "bksp" {
		if len(screen) <= 1 {
			return "0"
		}
		return screen[:len(screen)-1]
	}

	if op == "oct" {
		d, _ := strconv.Atoi(screen)
		return fmt.Sprintf("%o", d)
	}

	if strings.Contains(op, "->") {
		return strings.ReplaceAll(screen, string(op[0]), string(op[3]))
	}

	if strings.Contains(op, "/") {
		d, _ := strconv.Atoi(screen)
		x, _ := strconv.Atoi(op[1:])
		return strconv.Itoa(d / x) // gives floor
	}

	if strings.Contains(op, "*") {
		d, _ := strconv.Atoi(screen)
		x, _ := strconv.Atoi(op[1:])
		return strconv.Itoa(d * x)
	}

	return strings.TrimLeft(screen+op, "0")
}

// helper for part 2
func push_button_safe(screen string, op string) string {
	x := push_button(screen, op)
	if len(x) > 4 {
		return screen
	}
	return x
}

func part1(input []string) int {
	freq := make(map[int]int)
	sum := 0

	for _, op1 := range input {
		s1 := push_button("0", op1)
		for _, op2 := range input {
			s2 := push_button(s1, op2)
			for _, op3 := range input {
				s3 := push_button(s2, op3)
				x, _ := strconv.Atoi(s3)

				_, ok := freq[x]
				if !ok {
					sum += x
				}
				freq[x]++
			}
		}
	}
	return sum
}

func part2(input []string) int {
	type screen_op struct {
		screen string
		op_idx int
	}

	visited := make(map[screen_op]int)
	freq := make(map[string]int)
	sum := 0

	var dfs func(screen string, op_idx int)
	dfs = func(screen string, op_idx int) {
		// base case 1
		if op_idx >= len(input) {
			return
		}
		// base case 2
		_, ok := visited[screen_op{screen, op_idx}]
		if ok {
			return // been here before
		}

		s := push_button_safe(screen, input[op_idx])
		// fmt.Printf("on screen: %s opn: %s gives: %s\n", screen, input[op_idx], s)

		_, ok_ := freq[s]
		if !ok_ {
			vvv, _ := strconv.Atoi(s)
			sum += vvv
		}
		freq[s]++

		visited[screen_op{screen, op_idx}]++

		// this pattern is basically used when you don't know how many iterations you'll need
		for i := range len(input) {
			dfs(s, i)
			dfs(screen, i)
		}
	}

	dfs("0", 0)
	return sum
}

func main() {
	io := bufio.NewReader(os.Stdin)
	l, _ := io.ReadString('\n')
	l = strings.TrimSpace(l)
	input := strings.Split(strings.ReplaceAll(strings.ReplaceAll(l, "[", ""), "]", ""), " ")

	fmt.Println("input:", input)

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}
