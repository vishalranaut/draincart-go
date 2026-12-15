# Kubernetes

## Goal

Plan node drains under overlapping availability budgets.

## Decision

Represent each node by its impact on every disruption budget. Search include and skip branches, pruning infeasible combinations and branches that cannot improve the incumbent. The deterministic maximum batch is recalculated for each fresh cluster snapshot.

## Constraints

Offline planner for up to 24 candidate nodes. A workload may consume several budgets. Execute evictions through the Kubernetes API and recheck live budgets before each wave.

## Verification

Compare feasible drain batches with exhaustive subsets, including overlapping disruption budgets. Run [the checks](../engine_test.go) with `bash verify.sh`. The optional `bash benchmark.sh` measures the full verification cycle, including tool startup and compilation where applicable.
