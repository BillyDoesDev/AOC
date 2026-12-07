package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Coord struct {
	x int
	y int
}
type Node struct {
	targets []string
	inst    Coord
}

func part1(adj map[string]Node, dest_node string) Coord {
	var resolve func(node string) Coord

	resolve = func(node string) Coord {
		targets := adj[node].targets

		if len(targets) == 0 {
			// this is a coord
			return adj[node].inst
		}

		// case 1: integer oprtaion
		if len(targets) == 1 {
			nn := resolve(targets[0])
			return Coord{x: adj[node].inst.x + nn.x, y: adj[node].inst.y + nn.y}
		}

		// case 2: between
		nn1 := resolve(targets[0])
		nn2 := resolve(targets[1])
		return Coord{x: (nn1.x + nn2.x) / 2, y: (nn1.y + nn2.y) / 2}
	}

	return resolve(dest_node)
}

func main() {
	io := bufio.NewReader(os.Stdin)

	adj := make(map[string]Node)

	for {
		l, err := io.ReadString('\n')
		if err != nil {
			break
		}
		x := strings.Split(strings.TrimSpace(l), " is ")
		k, rem := x[0], x[1]
		// rem may either have from, between, or at
		if strings.Contains(rem, "from ") {
			x := strings.Split(rem, " from ")
			target := x[1]
			coords := strings.Split(x[0], ",")
			c_x, _ := strconv.Atoi(coords[0])
			c_y, _ := strconv.Atoi(coords[1])
			adj[k] = Node{targets: []string{target}, inst: Coord{x: c_x, y: c_y}}


		} else if strings.Contains(rem, "between ") {
			t := strings.Split(strings.Trim(rem, "between "), " and ")
			adj[k] = Node{targets: t}


		} else {
			coords := strings.Split(strings.Trim(rem, "at "), ",")
			c_x, _ := strconv.Atoi(coords[0])
			c_y, _ := strconv.Atoi(coords[1])
			adj[k] = Node{inst: Coord{x: c_x, y: c_y}}
		}
	}

	fmt.Printf("Part 1: %v\n", part1(adj, "SHOVEL"))
	// part 2 (and part 1, also) in python, sorry :/
	// just had to use a symbolic solver
}
