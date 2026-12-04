package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func relaxed_equal(a string, b string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range len(a) {
		if a[i] != b[i] {
			if a[i] == '?' || b[i] == '?' {
				continue // basically an equality
			} else {
				return false
			}
		}
	}
	return true
}

func get_repeating_seq(s string, relaxed bool) (int, string) {
	// fmt.Println(s)

	n := len(s)
	max_count := -999
	var repeating_seq string

	for i := 1; i <= n; i++ {
		repeat_count := 0
		target := s[:i]

		invalid := false
		for j := 0; j <= n; j += i {
			r := s[j:min(j+i, n)]

			if (relaxed && relaxed_equal(r, target[:len(r)])) || (!relaxed && r == target[:len(r)]) {
				repeat_count++
			} else {
				invalid = true
				break
			}
		}

		if !invalid {
			// fmt.Printf("for i:%d, rep: %s x%d\n", i, target, repeat_count)

			// ^ this SECOND i value is the final minimum repeat, when relaxed!
			// and this only works with part 2, since it exploits the fact that
			// any sequence with '?' counts
			// meaning, that '?' basically just behaves like a wildcard: a free character

			// of course, this could probably me modified to work with part 1,
			// by imposing certain restrictions, but I'm too lazy
			// I implemented the bruteforce method first, before even considering this
			// so, `relaxed`, in this function definition should have a default value of `false`
			if relaxed && i > 1 {
				return i, "" // second value is irrelevant here
			}
		}

		if !invalid && repeat_count > max_count {
			max_count = repeat_count
			repeating_seq = target
		}
	}

	// fmt.Println("----------")
	return max_count, repeating_seq
}

// bruteforce
func min_inst_per_line(line string) int {
	// LHS is simply redundant for repeating
	// line = strings.TrimRight(line, "?")

	freq := make(map[string]int)
	var charset []string

	for _, c := range line {
		if c == '?' {
			continue
		}

		_c := string(c)
		_, ok := freq[_c]
		if !ok {
			charset = append(charset, _c)
		}
		freq[_c]++
	}

	if len(charset) <= 1 {
		return 1
	}

	blanks := strings.Count(line, "?")
	// n_combinations := int(math.Pow(float64(len(charset)), float64(blanks)))
	// fmt.Println(charset, "blanks", blanks, "n_comb", n_combinations)

	// declare once, to use in recursive lambda
	var generate func(pos int, initial string)

	min_inst := 9999
	generate = func(pos int, initial string) {
		if pos == blanks {
			if len(initial) == blanks {
				// fmt.Println(initial)
				_i := 0
				_line := ""
				for _, c := range line {
					if c == '?' {
						_line += string(initial[_i])
						_i++
					} else {
						_line += string(c)
					}
				}

				_, rep_ := get_repeating_seq(_line, false)
				// fmt.Println(_line, "repeats ->", rep_)
				min_inst = min(min_inst, len(rep_))

			}
			return
		}

		for i := range len(charset) {
			// take
			initial += charset[i]
			generate(pos+1, initial)
			// not take
			initial = initial[:len(initial)-1]
			generate(pos+1, initial)

		}
	}
	generate(0, "")
	return min_inst
}

func part1(input []string) int {
	sum := 0
	for _, l := range input {
		sum += min_inst_per_line(l)
	}
	return sum
}

func part2(input []string) int {
	sum, _ := get_repeating_seq(strings.Join(input, ""), true)
	return sum
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var input []string

	for {
		l, err := in.ReadString('\n')
		l = strings.TrimSpace(l)
		input = append(input, l)
		if err != nil {
			break
		}
	}

	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}
