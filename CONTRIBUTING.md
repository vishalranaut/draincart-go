# Contributing

Run `bash verify.sh` before proposing changes. Include a minimal reproducer for each behavioral fix. Update [engine_test.go](engine_test.go) and describe the effect on memory use and running time.

Offline planner for up to 24 candidate nodes. A workload may consume several budgets. Execute evictions through the Kubernetes API and recheck live budgets before each wave.
