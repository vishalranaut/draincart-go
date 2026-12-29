package engine

import "testing"

func TestOverlapping(t *testing.T) {
	nodes := []Node{{"a", map[string]int{"x": 1, "y": 1}}, {"b", map[string]int{"x": 1}}, {"c", map[string]int{"y": 1}}}
	budget := map[string]int{"x": 1, "y": 1}
	w, e := Plan(nodes, budget, 3)
	if e != nil || len(w.Drain) != 2 || w.Drain[0] != "b" || w.Remaining["y"] != 0 || budget["x"] != 1 {
		t.Fatal(w, e)
	}
	w, _ = Plan(nodes[1:], w.Remaining, 3)
	if len(w.Drain) > 0 {
		t.Fatal(w)
	}
}
func TestAllMasks(t *testing.T) {
	for trial := 0; trial < 80; trial++ {
		ns := []Node{}
		for i := 0; i < 8; i++ {
			ns = append(ns, Node{string(rune('a' + i)), map[string]int{"x": (trial + i) % 3, "y": trial * i % 5}})
		}
		r, e := Plan(ns, map[string]int{"x": 4, "y": 6}, 8)
		best := 0
		for m := 0; m < 256; m++ {
			x, y, c := 0, 0, 0
			for i, n := range ns {
				if m&(1<<i) != 0 {
					x += n.Loss["x"]
					y += n.Loss["y"]
					c++
				}
			}
			if x <= 4 && y <= 6 && c > best {
				best = c
			}
		}
		if e != nil || len(r.Drain) != best {
			t.Fatal(trial, r, best)
		}
	}
}

func TestTiePreservesInputs(t *testing.T) {
	loss := map[string]int{"api": 1}
	nodes := []Node{{"z", loss}, {"a", loss}}
	budget := map[string]int{"api": 1}
	w, err := Plan(nodes, budget, 1)
	if err != nil || len(w.Drain) != 1 || w.Drain[0] != "a" || w.Remaining["api"] != 0 {
		t.Fatal(w, err)
	}
	w.Remaining["api"] = 99
	if nodes[0].Name != "z" || budget["api"] != 1 || loss["api"] != 1 {
		t.Fatal("plan changed caller-owned data")
	}
}
