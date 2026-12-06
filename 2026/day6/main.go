package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

/* returns corners, edges, vertices: (points of all 4 intersections) */
func graph_summary(graph map[string][]string, log_info bool) ([]string, []string, []string) {
	var corners []string
	var edges []string
	var vertices []string
	invalid := 0

	for k, v := range graph {
		if len(v) == 4 {
			vertices = append(vertices, k)
		} else if len(v) == 3 {
			edges = append(edges, k)
		} else if len(v) == 2 {
			corners = append(corners, k)
		} else {
			invalid++
		}
	}

	if log_info {
		fmt.Printf("[valid: %v] corners: %d, expected: %d\n", len(corners) == 4, len(corners), 4)
		fmt.Printf("[valid: %v] edges: %d, expected: %d\n", (len(edges)/4)*(len(edges)/4) == len(vertices), len(edges), len(vertices)*16/len(edges))
		fmt.Println("vertices:", len(vertices))
		fmt.Println("invalid:", invalid)
		fmt.Println("-------------------------------------")
	}

	return corners, edges, vertices
}

/* returns map: node->its distance from start_node */
func dijkstra(graph map[string][]string, start_node string) map[string]int {
	type weighed_node struct {
		dist int
		node string
	}

	visited := map[string]int{}
	queue := []weighed_node{{0, start_node}}

	for len(queue) != 0 {
		u := queue[0]
		queue = queue[1:]

		_, ok := visited[u.node]
		if ok {
			// we visited this node before
			continue
		}
		visited[u.node] = u.dist

		for _, v := range graph[u.node] {
			_, ok := visited[v]
			if !ok {
				queue = append(queue, weighed_node{u.dist + 1, v})
			}
		}
	}

	return visited
}

func part1(graph map[string][]string, vertices []string, corners []string) string {
	for _, node := range vertices {
		distance := dijkstra(graph, node)

		equidistant := true
		for i := range 3 {
			if distance[corners[i]] != distance[corners[i+1]] {
				equidistant = false
				break
			}
		}
		if equidistant {
			return node
		}
	}
	return "-1"
}

func part2(graph map[string][]string, starting_corner string, grid_size int) {
	type coords struct {
		y int
		x int
	}
	type Node struct {
		val   string
		coord coords
	}

	// init
	assigned := make(map[coords]string)
	assigned[coords{0, 0}] = starting_corner

	reserved_nodes := make(map[string]bool)
	reserved_nodes[starting_corner] = true

	dangling_nodes := []Node{{starting_corner, coords{0, 0}}}

	// start
	for len(dangling_nodes) != 0 {
		candidate := make(map[coords]map[string]int)
		for _, node := range dangling_nodes {
			// for this reference node, you can have at most two available coordinates
			// if it can't grow down, it only grows sideways
			// if it van't grow sides, it only grows down

			c1, c2 := coords{-1, -1}, coords{-1, -1}
			if node.coord.x+1 < grid_size {
				c1.y = node.coord.y
				c1.x = node.coord.x + 1
			}
			if node.coord.y+1 < grid_size {
				c2.y = node.coord.y + 1
				c2.x = node.coord.x
			}

			// fmt.Println("new coords, c1, c2:", c1, c2)

			// for any number of neighbors this node might have,
			// only two will be available at any given moment
			for _, nei := range graph[node.val] {
				if reserved_nodes[nei] {
					continue
				}

				// fmt.Println("neighbors for:", node.val, "->", nei, "[assigned]:", assigned)
				if c1.x != -1 && assigned[c1] == "" {
					if candidate[c1] == nil {
						candidate[c1] = make(map[string]int)
					}
					candidate[c1][nei]++
					// fmt.Println("c1", c1, "not taken; adding candidate:", candidate)
				}
				if c2.x != -1 && assigned[c2] == "" {
					if candidate[c2] == nil {
						candidate[c2] = make(map[string]int)
					}
					candidate[c2][nei]++
					// fmt.Println("c2", c2, "not taken; adding candidate:", candidate)
				}
			}
		}
		// fmt.Println("candidates:", candidate)
		dangling_nodes = []Node{}

		// need to make sure candidate is first sorted by the length of its keys
		// then, make sure, keys are sorted by their frequencies
		type f_m struct {
			node  string
			count int
		}

		type c_s struct {
			coord coords
			v     []f_m
		}

		var c_s_arr []c_s

		for c, v := range candidate {
			var f_m_arr []f_m
			for n, c := range v {
				f_m_arr = append(f_m_arr, f_m{n, c})
			}
			sort.Slice(f_m_arr, func(i, j int) bool { return f_m_arr[i].count > f_m_arr[j].count })

			c_s_arr = append(c_s_arr, c_s{c, f_m_arr})
		}
		sort.Slice(c_s_arr, func(i, j int) bool { return len(c_s_arr[i].v) > len(c_s_arr[j].v) })

		// fmt.Println("sorted candidates:", c_s_arr)

		for _, x := range c_s_arr {
			coord, freq_map := x.coord, x.v

			for _, y := range freq_map {
				if !reserved_nodes[y.node] && assigned[coord] == "" {
					assigned[coord] = y.node
					dangling_nodes = append(dangling_nodes, Node{y.node, coord})
					reserved_nodes[y.node] = true
					break
				}
			}
		}

		// fmt.Println("assigned:", assigned, "dangling:", dangling_nodes, "\n")
	}

	reverse_assigned := make(map[string]coords)
	for k, v := range assigned {
		reverse_assigned[v] = k
	}

	// for sample
	// c1 := coords{y: 11, x: 20}
	// c2 := coords{y: 10, x: 22}
	// c3 := coords{y: 12, x: 20}

	// for actual input
	c1 := coords{y: 47, x: 30}
	c2 := coords{y: 29, x: 59}
	c3 := coords{y: 56, x: 35}

	fmt.Println("\nPart 2 analysis:")

	fmt.Printf("[1] given: %v <- maps to -> %v\n", c1, reverse_assigned["1"])
	fmt.Printf("[2] given: %v <- maps to -> %v\n", c2, reverse_assigned["2"])
	fmt.Printf("[3] given: %v <- maps to -> %v\n", c3, reverse_assigned["3"])

	// target is 7 for sample
	fmt.Println("target: 2026 - maps to ->", reverse_assigned["2026"])
}

func main() {
	io := bufio.NewReader(os.Stdin)
	graph := make(map[string][]string)

	for {
		l, err := io.ReadString('\n')
		if err != nil {
			break
		}
		l = strings.TrimSpace(l)
		l_ := strings.Split(l, "-")
		k, remaining := l_[0], l_[1]

		for c := range strings.SplitSeq(remaining, ",") {
			graph[k] = append(graph[k], c)
			graph[c] = append(graph[c], k)
		}
	}

	corners, edges, vertices := graph_summary(graph, true)

	fmt.Printf("Part 1 [center]: %s\n", part1(graph, vertices, corners))

	part2(graph, corners[0], len(edges)/4+2)
}
