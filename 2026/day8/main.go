package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func reverse_string(s string) string {
	r := []rune(s)
	slices.Reverse(r)
	return string(r)
}

func solve_naive(seed string, start int, length int) {
	password := seed
	l := start + length

	for i := 0; i < l && len(password) <= l; i++ {
		to_append := password[i : i+i+1]
		password += reverse_string(to_append)
	}

	fmt.Println(password[start-1:][:length])
}

func get_root(c int) int {
	d := 1 - 4*(-c)
	if d < 0 {
		fmt.Println("[*] root not real")
		return -1
	}
	x1 := int(math.Floor((-1 + math.Sqrt(float64(d))) / 2))
	x2 := int(math.Floor((-1 - math.Sqrt(float64(d))) / 2))
	return max(x1, x2)
}

func solve(seed string, start int, length int) {
	idx_map := make(map[int]rune)
	for i, c := range seed {
		idx_map[i] = c
	}
	l := len(seed)

	var get_ch func(idx int) rune
	get_ch = func(idx int) rune {
		v, ok := idx_map[idx]
		if ok {
			return v
		}

		step := get_root((idx-l)*2) + 1
		last_idx := l + ((1+step)*step)/2 - 1

		// basically now, we populate the map
		// idx_map[last_idx -0] = idx_map[step-1 +0]
		// idx_map[last_idx -1] = idx_map[step-1 +1]
		// idx_map[last_idx -2] = idx_map[step-1 +2] ... // up to step times in total, provided step-1+x exists
		for i := range step {
			_, ok := idx_map[step-1+i]
			if !ok {
				get_ch(step - 1 + i) // this will populate the map
			}
			idx_map[last_idx-i] = idx_map[step-1+i]
		}
		// done populating for this batch
		return idx_map[idx]
	}

	for i := start - 1; i < start-1+length; i++ {
		fmt.Print(string(get_ch(i)))
	}
	fmt.Println()
}

func main() {
	io := bufio.NewReader(os.Stdin)
	var seed string
	var start, length int

	for i := range 3 {
		l, _ := io.ReadString('\n')
		x := strings.Split(strings.TrimSpace(l), ": ")[1]
		v, _ := strconv.Atoi(x)
		switch i {
		case 0:
			seed = x
		case 1:
			start = v
		default:
			length = v
		}
	}

	fmt.Print("Part 1: "); solve_naive(seed, start, length)
	fmt.Print("Part 2: "); solve(seed, 100000000000000+start, length)
}
