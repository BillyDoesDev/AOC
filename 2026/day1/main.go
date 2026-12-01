package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// structs can have indices
type dict struct {
	key string
	val int
}

func main() {
	in := bufio.NewReader(os.Stdin)
	freq := make(map[string]int)

	// construct frequency map
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		freq[line]++
	}

	// convert to []struct
	var d []dict
	for k, v := range freq {
		d = append(d, dict{k, v})
	}

	sort.Slice(d, func(i, j int) bool { return d[i].val > d[j].val })

	prod := 1
	for i := range 3 {
		k, _ := strconv.Atoi(d[i].key)
		prod *= k
	}
	fmt.Printf("Part 1: %v [%d]\n", d[:3], prod)

	prod = 1
	for i := len(d); i > len(d)-3; i-- {
		k, _ := strconv.Atoi(d[i-1].key)
		prod *= k
	}
	fmt.Printf("Part 2: %v [%d]\n", d[len(d)-3:], prod)
}
