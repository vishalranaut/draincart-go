package engine

import (
	"fmt"
	"sort"
)

type Node struct {
	Name string
	Loss map[string]int
}
type Wave struct {
	Drain     []string
	Remaining map[string]int
}

func Plan(nodes []Node, budgets map[string]int, limit int) (Wave, error) {
	if limit < 0 || len(nodes) > 24 {
		return Wave{}, fmt.Errorf("invalid planning bounds")
	}
	nodes = append([]Node(nil), nodes...)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
	left := map[string]int{}
	for k, b := range budgets {
		if b < 0 {
			return Wave{}, fmt.Errorf("negative budget")
		}
		left[k] = b
	}
	for i, n := range nodes {
		if n.Name == "" || i > 0 && n.Name == nodes[i-1].Name {
			return Wave{}, fmt.Errorf("duplicate or missing node")
		}
		for k, c := range n.Loss {
			if _, ok := left[k]; !ok || c < 0 {
				return Wave{}, fmt.Errorf("invalid impact")
			}
		}
	}
	var best, cur []int
	var search func(int)
	search = func(i int) {
		if len(cur) > len(best) {
			best = append([]int(nil), cur...)
		}
		if len(best) >= limit || len(cur)+len(nodes)-i <= len(best) {
			return
		}
		n := nodes[i]
		ok := true
		for k, c := range n.Loss {
			if left[k] < c {
				ok = false
				break
			}
		}
		if ok {
			for k, c := range n.Loss {
				left[k] -= c
			}
			cur = append(cur, i)
			search(i + 1)
			cur = cur[:len(cur)-1]
			for k, c := range n.Loss {
				left[k] += c
			}
		}
		search(i + 1)
	}
	search(0)
	result := Wave{Remaining: left}
	for _, i := range best {
		result.Drain = append(result.Drain, nodes[i].Name)
		for k, c := range nodes[i].Loss {
			left[k] -= c
		}
	}
	return result, nil
}
