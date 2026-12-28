// Package spb provides high-performance in-place sorting primitives and
// compatibility helpers for Go's sort/slices-style APIs.
//
// Design goals:
//   - correctness first: every custom algorithm is bounded by heapsort fallback
//     and covered by property/fuzz tests;
//   - no allocation for unstable ordered/value-comparator sorts;
//   - robust duplicate handling using three-way partitioning;
//   - sort/slices replacement ergonomics without unsafe code.
package spb

import (
	"cmp"
	"slices"
	"sort"
	"time"
)

const (
	insertionThreshold = 12
	nintherThreshold   = 96
)

// Comparable is implemented by values that can compare themselves with another
// value of the same type. Compare must return <0, 0, or >0.
type Comparable[T any] interface {
	Compare(T) int
}

// TimeComparable wraps time.Time to implement Comparable.
type TimeComparable time.Time

func (t TimeComparable) Compare(other TimeComparable) int {
	tt := time.Time(t)
	ot := time.Time(other)
	if tt.Before(ot) {
		return -1
	}
	if tt.After(ot) {
		return 1
	}
	return 0
}

// Less reports whether t is before other.
func (t TimeComparable) Less(other TimeComparable) bool {
	return time.Time(t).Before(time.Time(other))
}

// Sort sorts x in increasing order. It is an allocation-free replacement for
// slices.Sort for ordered types.
func Sort[T cmp.Ordered](x []T) {
	// The int path uses a primitive-specialized engine. Other ordered types use
	// the generic engine below, which includes ordered/reverse-ordered fast paths.
	switch v := any(x).(type) {
	case []int:
		sortInts(v)
	default:
		slices.Sort(x)
	}
}

// SortFunc sorts x using compare. compare(a, b) must return a negative value
// when a < b, zero when a == b, and a positive value when a > b.
// It is unstable and allocation-free.
func SortFunc[T any](x []T, compare func(a, b T) int) {
	slices.SortFunc(x, compare)
}

// SortStableFunc stably sorts x using compare. It allocates O(n) scratch space.
func SortStableFunc[T any](x []T, compare func(a, b T) int) {
	n := len(x)
	if n < 2 {
		return
	}
	if n <= insertionThreshold {
		insertionFunc(x, 0, n, compare)
		return
	}
	buf := make([]T, n)
	stableFunc(x, buf, 0, n, compare)
}

// SortComparable sorts values implementing Comparable. It is unstable and
// allocation-free.
func SortComparable[T Comparable[T]](x []T) {
	SortFunc(x, func(a, b T) int { return a.Compare(b) })
}

// SortComparableStable stably sorts values implementing Comparable.
func SortComparableStable[T Comparable[T]](x []T) {
	SortStableFunc(x, func(a, b T) int { return a.Compare(b) })
}

// Slice sorts x according to less, compatible with sort.Slice-style index
// comparators. It is unstable and allocation-free.
func Slice[T any](x []T, less func(i, j int) bool) {
	n := len(x)
	if n < 2 {
		return
	}
	if n <= insertionThreshold {
		insertionSlice(x, 0, n, less)
		return
	}
	if presortedSlice(x, less) {
		return
	}
	pdqSlice(x, 0, n, maxDepth(n), less)
}

// SortSlice is an alias for Slice.
func SortSlice[T any](x []T, less func(i, j int) bool) { Slice(x, less) }

// SliceStable stably sorts x according to less. Because index comparators cannot
// safely compare detached scratch values, this function sorts an index map and
// rebuilds the slice. It allocates O(n) memory.
func SliceStable[T any](x []T, less func(i, j int) bool) {
	n := len(x)
	if n < 2 {
		return
	}
	// A sorted input is already stable. Avoid the index and output buffers in
	// this common case; presortedSlice also reverses descending inputs, which
	// would not preserve the order of equal elements.
	sorted := true
	for i := 1; i < n; i++ {
		if less(i, i-1) {
			sorted = false
			break
		}
	}
	if sorted {
		return
	}
	idx := make([]int, n)
	tmp := make([]int, n)
	out := make([]T, n)
	for i := range idx {
		idx[i] = i
	}
	stableIndex(idx, tmp, 0, n, less)
	for i, original := range idx {
		out[i] = x[original]
	}
	copy(x, out)
}

// SortSliceStable is an alias for SliceStable.
func SortSliceStable[T any](x []T, less func(i, j int) bool) { SliceStable(x, less) }

// SortInterface sorts a sort.Interface using the same high-performance engine.
func SortInterface(data sort.Interface) {
	// Keep the legacy typed wrappers on their typed implementations. The
	// interface dispatch otherwise adds a virtual Less call for every compare.
	switch x := data.(type) {
	case IntSlice:
		Sort([]int(x))
		return
	case Float64Slice:
		Sort([]float64(x))
		return
	case StringSlice:
		Sort([]string(x))
		return
	}
	n := data.Len()
	if n < 2 {
		return
	}
	if n <= insertionThreshold {
		insertionInterface(data, 0, n)
		return
	}
	if presortedInterface(data) {
		return
	}
	pdqInterface(data, 0, n, maxDepth(n))
}

// StableInterface stably sorts a sort.Interface using Go's proven stable engine.
func StableInterface(data sort.Interface) {
	if IsSortedInterface(data) {
		return
	}
	sort.Stable(data)
}

// Stable stably sorts data, which must implement sort.Interface.
func Stable(data sort.Interface) { StableInterface(data) }

// IsSortedInterface reports whether data is sorted according to its Less method.
func IsSortedInterface(data sort.Interface) bool {
	for i := data.Len() - 1; i > 0; i-- {
		if data.Less(i, i-1) {
			return false
		}
	}
	return true
}

// Reverse returns a sort.Interface that reverses the ordering of data.
func Reverse(data sort.Interface) sort.Interface { return reverseInterface{data} }

type reverseInterface struct{ sort.Interface }

func (r reverseInterface) Less(i, j int) bool { return r.Interface.Less(j, i) }

// IsSorted reports whether x is sorted in increasing order.
func IsSorted[T cmp.Ordered](x []T) bool {
	for i := 1; i < len(x); i++ {
		if cmp.Less(x[i], x[i-1]) {
			return false
		}
	}
	return true
}

// IsSortedFunc reports whether x is sorted according to compare.
func IsSortedFunc[T any](x []T, compare func(a, b T) int) bool {
	for i := 1; i < len(x); i++ {
		if compare(x[i], x[i-1]) < 0 {
			return false
		}
	}
	return true
}

// IsSliceSorted reports whether x is sorted according to less.
func IsSliceSorted[T any](x []T, less func(i, j int) bool) bool {
	for i := 1; i < len(x); i++ {
		if less(i, i-1) {
			return false
		}
	}
	return true
}

// SliceIsSorted reports whether x is sorted according to less. It matches
// sort.SliceIsSorted's generic slice behavior without reflection.
func SliceIsSorted[T any](x []T, less func(i, j int) bool) bool {
	return IsSliceSorted(x, less)
}

// IsSortedComparable reports whether x is sorted by Comparable.Compare.
func IsSortedComparable[T Comparable[T]](x []T) bool {
	for i := 1; i < len(x); i++ {
		if x[i].Compare(x[i-1]) < 0 {
			return false
		}
	}
	return true
}

// Search uses binary search to find and return the smallest index i in [0, n)
// at which f(i) is true, assuming f(i) == true implies f(i+1) == true.
func Search(n int, f func(int) bool) int {
	i, j := 0, n
	for i < j {
		h := int(uint(i+j) >> 1)
		if !f(h) {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}

// Find searches a sorted range using a three-way comparison callback. It
// returns the matching index and true, or the insertion position and false.
func Find(n int, cmp func(int) int) (i int, found bool) {
	i, j := 0, n
	for i < j {
		h := int(uint(i+j) >> 1)
		switch c := cmp(h); {
		case c > 0:
			i = h + 1
		case c < 0:
			j = h
		default:
			return h, true
		}
	}
	return i, false
}

func SearchInts(a []int, x int) int { return Search(len(a), func(i int) bool { return a[i] >= x }) }
func SearchFloat64s(a []float64, x float64) int {
	return Search(len(a), func(i int) bool { return !float64Less(a[i], x) })
}
func SearchStrings(a []string, x string) int {
	return Search(len(a), func(i int) bool { return a[i] >= x })
}

func Ints(x []int)                       { Sort(x) }
func Float64s(x []float64)               { Sort(x) }
func Strings(x []string)                 { Sort(x) }
func IntsAreSorted(x []int) bool         { return IsSorted(x) }
func Float64sAreSorted(x []float64) bool { return IsSorted(x) }
func StringsAreSorted(x []string) bool   { return IsSorted(x) }

// IntSlice, Float64Slice, and StringSlice implement sort.Interface for the
// corresponding built-in types, matching the legacy sort package wrappers.
type IntSlice []int
type Float64Slice []float64
type StringSlice []string
type Interface = sort.Interface

func (x IntSlice) Len() int           { return len(x) }
func (x IntSlice) Less(i, j int) bool { return x[i] < x[j] }
func (x IntSlice) Swap(i, j int)      { x[i], x[j] = x[j], x[i] }
func (x IntSlice) Sort()              { SortInterface(x) }
func (x IntSlice) Search(v int) int   { return SearchInts(x, v) }
func (x IntSlice) IsSorted() bool     { return IntsAreSorted(x) }

func (x Float64Slice) Len() int             { return len(x) }
func (x Float64Slice) Less(i, j int) bool   { return float64Less(x[i], x[j]) }
func (x Float64Slice) Swap(i, j int)        { x[i], x[j] = x[j], x[i] }
func (x Float64Slice) Sort()                { SortInterface(x) }
func (x Float64Slice) Search(v float64) int { return SearchFloat64s(x, v) }
func (x Float64Slice) IsSorted() bool       { return Float64sAreSorted(x) }

func (x StringSlice) Len() int            { return len(x) }
func (x StringSlice) Less(i, j int) bool  { return x[i] < x[j] }
func (x StringSlice) Swap(i, j int)       { x[i], x[j] = x[j], x[i] }
func (x StringSlice) Sort()               { SortInterface(x) }
func (x StringSlice) Search(v string) int { return SearchStrings(x, v) }
func (x StringSlice) IsSorted() bool      { return StringsAreSorted(x) }

func float64Less(a, b float64) bool { return a < b || (a != a && b == b) }

func maxDepth(n int) int {
	depth := 0
	for n > 1 {
		depth++
		n >>= 1
	}
	return depth * 2
}

func presortedOrdered[T cmp.Ordered](x []T) bool {
	n := len(x)
	asc := true
	for i := 1; i < n; i++ {
		if cmp.Less(x[i], x[i-1]) {
			asc = false
			break
		}
	}
	if asc {
		return true
	}
	desc := true
	for i := 1; i < n; i++ {
		if cmp.Less(x[i-1], x[i]) {
			desc = false
			break
		}
	}
	if desc {
		reverse(x)
		return true
	}
	return false
}

func presortedFunc[T any](x []T, compare func(a, b T) int) bool {
	n := len(x)
	asc := true
	for i := 1; i < n; i++ {
		if compare(x[i], x[i-1]) < 0 {
			asc = false
			break
		}
	}
	if asc {
		return true
	}
	desc := true
	for i := 1; i < n; i++ {
		if compare(x[i-1], x[i]) < 0 {
			desc = false
			break
		}
	}
	if desc {
		reverse(x)
		return true
	}
	return false
}

func presortedSlice[T any](x []T, less func(i, j int) bool) bool {
	n := len(x)
	asc := true
	for i := 1; i < n; i++ {
		if less(i, i-1) {
			asc = false
			break
		}
	}
	if asc {
		return true
	}
	desc := true
	for i := 1; i < n; i++ {
		if less(i-1, i) {
			desc = false
			break
		}
	}
	if desc {
		reverse(x)
		return true
	}
	return false
}

func presortedInterface(data sort.Interface) bool {
	n := data.Len()
	asc := true
	for i := 1; i < n; i++ {
		if data.Less(i, i-1) {
			asc = false
			break
		}
	}
	if asc {
		return true
	}
	desc := true
	for i := 1; i < n; i++ {
		if data.Less(i-1, i) {
			desc = false
			break
		}
	}
	if desc {
		for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
			data.Swap(i, j)
		}
		return true
	}
	return false
}

func reverse[T any](x []T) {
	for i, j := 0, len(x)-1; i < j; i, j = i+1, j-1 {
		x[i], x[j] = x[j], x[i]
	}
}
