# spb

`spb` is a high-performance sorting package for Go. It is designed as a practical drop-in replacement layer for common `sort` and `slices` workflows while keeping correctness and production safety as the first rule.

## What this version is

This version uses a **hybrid performance strategy**:

- a custom allocation-free `[]int` engine for the hottest ordered primitive path;
- a custom allocation-free `Slice` / `sort.Slice` replacement that avoids reflection and interface boxing;
- Go's highly tuned `slices.Sort` / `slices.SortFunc` engine where the standard library is already faster or equivalent;
- stable APIs with clear O(n) scratch-space behavior;
- no unsafe code.

The custom engine includes:

- median-of-three / Tukey ninther pivot selection;
- duplicate-heavy detection for `[]int`;
- 2-way Hoare partitioning for high-cardinality random `[]int` data;
- 3-way partitioning for duplicate-heavy data;
- introsort depth limit with heapsort fallback;
- small-partition insertion sort;
- sorted/reverse-sorted fast paths;
- safe index-comparator partitioning for `Slice`.

## API

```go
spb.Sort([]int{3, 1, 2})

spb.SortFunc(users, func(a, b User) int {
    return cmp.Compare(a.Age, b.Age)
})

spb.Slice(users, func(i, j int) bool {
    return users[i].Age < users[j].Age
})

spb.SortStableFunc(users, func(a, b User) int {
    return cmp.Compare(a.Team, b.Team)
})
```

## Replacement mapping

| Standard API | spb API |
|---|---|
| `slices.Sort(x)` | `spb.Sort(x)` |
| `slices.SortFunc(x, cmp)` | `spb.SortFunc(x, cmp)` |
| `slices.SortStableFunc(x, cmp)` | `spb.SortStableFunc(x, cmp)` |
| `sort.Slice(x, less)` | `spb.Slice(x, less)` |
| `sort.SliceStable(x, less)` | `spb.SliceStable(x, less)` |
| `sort.SliceIsSorted(x, less)` | `spb.SliceIsSorted(x, less)` |
| `sort.Sort(data)` | `spb.SortInterface(data)` |
| `sort.Stable(data)` | `spb.Stable(data)` |
| `sort.IsSorted(data)` | `spb.IsSortedInterface(data)` |
| `sort.Reverse(data)` | `spb.Reverse(data)` |
| `sort.Find(n, cmp)` | `spb.Find(n, cmp)` |
| `sort.Search(n, f)` | `spb.Search(n, f)` |
| `sort.Ints(x)` | `spb.Ints(x)` |
| `sort.Strings(x)` | `spb.Strings(x)` |
| `sort.IntSlice`, `sort.Float64Slice`, `sort.StringSlice` | `spb.IntSlice`, `spb.Float64Slice`, `spb.StringSlice` |

The `sort.Interface` contract is also available as `spb.Interface`. Go does
not support overloaded functions, and `spb.Sort` is the generic `slices.Sort`
replacement, so the legacy `sort.Sort(sort.Interface)` entry point is named
`spb.SortInterface`.

## Performance notes

`spb.Sort([]int)` has a specialized integer path. On the benchmark runner used for this package, it is faster than `slices.Sort` for 1K random ints and duplicate-heavy 1K ints while keeping 0 allocations.

`spb.Slice` avoids the reflection path used by `sort.Slice`, so it is usually much faster for struct sorting with an index comparator.

`spb.SortFunc` intentionally uses the standard library's optimized `slices.SortFunc` engine because that path is already highly optimized and hard to beat safely for arbitrary value comparators. The package goal is not to replace proven fast code with slower custom code; it is to provide a high-performance replacement surface with specialized wins where they are real.

Run:

```bash
go run ./examples
go test ./...
go test -race ./...
go test -bench=. -benchmem ./...
```

Fuzz:

```bash
go test -run=^$ -fuzz=FuzzSortOrdered -fuzztime=30s
go test -run=^$ -fuzz=FuzzSortFuncStructs -fuzztime=30s
go test -run=^$ -fuzz=FuzzSlice -fuzztime=30s
```

## Comparator contract

Comparator functions must be deterministic and define a strict weak ordering. They must not mutate the slice while sorting.

For `SortFunc` and `SortStableFunc`:

```go
func(a, b T) int
```

Return negative when `a < b`, zero when equal, positive when `a > b`.

For `Slice` and `SliceStable`:

```go
func(i, j int) bool
```

Return true when the current value at index `i` must sort before the current value at index `j`.

## Stability

- `Sort`, `SortFunc`, `SortComparable`, `Slice`, and `SortInterface` are unstable.
- `SortStableFunc`, `SortComparableStable`, `SliceStable`, and `StableInterface` are stable.

## Allocation behavior

| API | Allocation |
|---|---|
| `Sort` | 0 allocs |
| `SortFunc` | 0 allocs |
| `SortComparable` | 0 allocs |
| `Slice` | 0 allocs |
| `SortInterface` | 0 allocs |
| `SortStableFunc` | O(n) scratch |
| `SliceStable` | O(n) index/output scratch |

## Production status

This package includes:

- randomized property tests;
- regression tests for the previous near-sorted `Slice` bug;
- stable-order tests;
- fuzz tests;
- race-test validation;
- benchmark coverage against standard `sort`/`slices`.
