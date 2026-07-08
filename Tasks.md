# Tasks

## Done

- [x] Replaced fragile adaptive Shell-sort path.
- [x] Implemented custom allocation-free `[]int` ordered sort fast path.
- [x] Added duplicate-heavy detection for `[]int`.
- [x] Added Hoare 2-way partitioning for high-cardinality random `[]int` data.
- [x] Added three-way partitioning for duplicate-heavy `[]int` data.
- [x] Kept `SortFunc` on the proven standard-library engine where it is faster/equivalent.
- [x] Implemented custom allocation-free index-comparator `Slice` replacement.
- [x] Added heapsort fallback for worst-case bound.
- [x] Added sorted and reverse-sorted fast paths.
- [x] Added stable value-comparator sort.
- [x] Added stable index-comparator sort.
- [x] Added sort.Interface compatibility helpers.
- [x] Added search helpers.
- [x] Added Comparable support.
- [x] Added tests across random, sorted, reverse, duplicate, all-equal, and nearly sorted data.
- [x] Added regression test for near-sorted index-comparator sorting.
- [x] Added fuzz tests.
- [x] Added benchmark comparison against `sort` and `slices`.
- [x] Added README and SECURITY documentation.

## Remaining

- [ ] Optional future work: add type-specialized fast paths for `int64`, `uint64`, `float64`, and `string` only when benchmarks prove they beat the standard library on target CPUs.
- [ ] Optional future work: opt-in scratch-buffer radix sort for very large numeric slices.
