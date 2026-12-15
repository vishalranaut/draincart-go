# draincart-go

Plan node drains under overlapping availability budgets.

Represent each node by its impact on every disruption budget. Search include and skip branches, pruning infeasible combinations and branches that cannot improve the incumbent. The deterministic maximum batch is recalculated for each fresh cluster snapshot.

## Run the checks

Use Go 1.23 or newer with a C compiler for the race detector. From the repository root run the same checks as CI.

```sh
bash verify.sh
```

## Executable example

[Source](engine.go) · [Full test suite](engine_test.go) · [Design decision](docs/design.md)

Compare feasible drain batches with exhaustive subsets, including overlapping disruption budgets. The following example is the full contents of `engine_test.go`.

```go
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
```

## Limits

Offline planner for up to 24 candidate nodes. A workload may consume several budgets. Execute evictions through the Kubernetes API and recheck live budgets before each wave.

## Further work

Score topology. See [contribution notes](CONTRIBUTING.md) and [license](LICENSE).
