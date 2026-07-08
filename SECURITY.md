# Security and correctness

Sorting code is data-integrity-sensitive. Incorrect ordering can corrupt pagination, billing, reporting, audit trails, priority processing, deduplication, and reconciliation.

This package avoids unsafe code and does not keep global mutable sort state. All unstable sorting paths are in-place and allocation-free. Worst-case runtime is bounded with an introsort depth limit and heapsort fallback.

## Supported guarantees

- deterministic result for valid comparators
- no unsafe memory tricks
- no goroutines or background workers
- no global random state
- no data races inside the package
- no reflection in generic hot paths
- no mutation outside the provided slice

## Not guaranteed

No sorting package can produce a meaningful result when the comparator is invalid. The comparator must be deterministic, transitive, and must not mutate the slice or depend on changing external state.

## Validation commands

```bash
go test ./...
go test -race ./...
go test -run=^$ -fuzz=FuzzSortOrdered -fuzztime=30s
go test -run=^$ -fuzz=FuzzSortFuncStructs -fuzztime=30s
go test -run=^$ -fuzz=FuzzSlice -fuzztime=30s
```
