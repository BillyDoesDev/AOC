package main

import "fmt"

const color_seq = "roygbv"

var d map[string]int // color -> index/dist map

func dist(a, b string) int {
	start, end := d[a], d[b]
	if start < end {
		return end - start
	}
	return 6 - start + end
}

func part1(input string) int {
	sum := 0
	prev := "r"
	for _, c := range input {
		x := string(c)
		sum += dist(prev, x)
		prev = x
	}
	return sum
}

func get_valid_farthest_color(c string, freq map[string]int) (string, int) {
	var count int
	var color string

	for i := 6; i >= 0; i-- {
		color = string(color_seq[(d[c]+i)%6])
		v, ok := freq[color]
		count = v
		if ok {
			break
		}
	}
	return color, count
}

func part2(input string) int {
	freq := make(map[string]int)
	for _, c := range input {
		freq[string(c)]++
	}
	prev := "r"
	rearragnged := ""

	for len(freq) != 0 {
		next, next_count := get_valid_farthest_color(prev, freq)
		for range next_count {
			rearragnged += next
		}
		delete(freq, next)
		prev = next
	}

	return part1(rearragnged)
}

func main() {
	// initialise color -> index/dist map
	d = make(map[string]int)
	for i, c := range color_seq {
		d[string(c)] = i
	}

	var input string
	fmt.Scanf("%s", &input)

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}
