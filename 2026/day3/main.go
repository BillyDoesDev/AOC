package main

import "fmt"

func part1(input []string) {
	n := len(input)
	squares := 0

	for y := range n {
		for x := range n {
			if input[y][x] == '.' {
				continue
			}
			// else, there's a #
			for i := x + 1; i < n; i++ {
				if input[y][i] == '.' {
					continue
				}
				// else, we found a # in this line
				// thus, the two vertices we have in
				// this line are y, x and y, i
				// the next, in clockwise direction
				// are: y+x-i, i and y+x-i, x
				// should these be #, we have a square
				_y := y + x - i
				if _y >= n || _y < 0 {
					break // not feasible
				}

				if input[_y][i] == '#' && input[_y][x] == '#' {
					squares++
					// fmt.Printf("flagged square [y, x]: (%d, %d), (%d, %d), (%d, %d), (%d, %d)\n", y, x, y, i, _y, i, _y, x)
				}
			}
		}
	}

	fmt.Println("Part 1:", squares)
}

func part2(input []string) {
	n := len(input)
	squares := 0

	for y := range n {
		for x := range n {
			if input[y][x] == '.' {
				continue
			}
			// else, there's a #, here at y,x

			// previously, in part 1, we did a linear scan
			// now, our scan area is the entire rectangle
			// to our right and below (starting from the same level)
			for y_ := y; y_ < n; y_++ {
				for x_ := x + 1; x_ < n; x_++ {
					if input[y_][x_] == '.' {
						continue
					}

					// we now need the remaining two vertices
					p, q := y_-y, x_-x
					y3, x3 := y_+q, x_-p
					y4, x4 := y3-p, x3-q

					if max(y3, x3, y4, x4) >= n || min(y3, x3, y4, x4) < 0 {
						break // not feasible
					}

					if input[y3][x3] == '#' && input[y4][x4] == '#' {
						squares++
					}
				}
			}
		}
	}

	fmt.Println("Part 2:", squares)
}

func main() {
	var s string
	fmt.Scanln(&s)
	var input []string
	input = append(input, s)

	for range len(s) - 1 {
		fmt.Scanln(&s)
		input = append(input, s)
	}

	part1(input)
	part2(input)
}
