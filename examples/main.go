// Command examples demonstrates the standard-library sort/slices APIs beside
// their spb equivalents and runs repeatable microbenchmarks.
package main

import (
	"cmp"
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"time"

	"github.com/oarkflow/spb"
)

type record struct {
	Key int
	Seq int
}

type recordsByKey []record

func (r recordsByKey) Len() int           { return len(r) }
func (r recordsByKey) Less(i, j int) bool { return r[i].Key < r[j].Key }
func (r recordsByKey) Swap(i, j int)      { r[i], r[j] = r[j], r[i] }

func main() {
	showExamples()
	runBenchmarks()
}

func showExamples() {
	fmt.Println("sort and slices API examples")

	// Ordered values: standard sort/slices and spb.
	stdInts := []int{8, 2, 7, 1, 9, 3}
	spbInts := slices.Clone(stdInts)
	sort.Ints(stdInts)
	spb.Ints(spbInts)
	fmt.Printf("sort.Ints: %v | spb.Ints: %v\n", stdInts, spbInts)

	stdFloats := []float64{3.5, -1, 2.25}
	spbFloats := slices.Clone(stdFloats)
	sort.Float64s(stdFloats)
	spb.Float64s(spbFloats)
	fmt.Printf("sort.Float64s: %v | spb.Float64s: %v\n", stdFloats, spbFloats)

	stdStrings := []string{"pear", "apple", "orange"}
	spbStrings := slices.Clone(stdStrings)
	sort.Strings(stdStrings)
	spb.Strings(spbStrings)
	fmt.Printf("sort.Strings: %v | spb.Strings: %v\n", stdStrings, spbStrings)

	stdOrdered := []int{5, 1, 4, 2, 3}
	spbOrdered := slices.Clone(stdOrdered)
	slices.Sort(stdOrdered)
	spb.Sort(spbOrdered)
	fmt.Printf("slices.Sort: %v | spb.Sort: %v\n", stdOrdered, spbOrdered)

	// Comparator-based and stable sorts.
	stdRecords := []record{{2, 0}, {1, 1}, {2, 2}, {1, 3}}
	spbRecords := slices.Clone(stdRecords)
	slices.SortFunc(stdRecords, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
	spb.SortFunc(spbRecords, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
	fmt.Printf("slices.SortFunc: %v | spb.SortFunc: %v\n", stdRecords, spbRecords)

	stdStable := slices.Clone(stdRecords)
	spbStable := slices.Clone(stdRecords)
	slices.SortStableFunc(stdStable, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
	spb.SortStableFunc(spbStable, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
	fmt.Printf("stable SortFunc: %v | spb stable: %v\n", stdStable, spbStable)

	// Index comparator, stable index comparator, and sortedness checks.
	stdByIndex := slices.Clone(stdRecords)
	spbByIndex := slices.Clone(stdRecords)
	stdLess := func(i, j int) bool { return stdByIndex[i].Key < stdByIndex[j].Key }
	spbLess := func(i, j int) bool { return spbByIndex[i].Key < spbByIndex[j].Key }
	sort.Slice(stdByIndex, stdLess)
	spb.Slice(spbByIndex, spbLess)
	fmt.Printf("sort.Slice: %v | spb.Slice: %v\n", stdByIndex, spbByIndex)

	stdStableByIndex := slices.Clone(stdRecords)
	spbStableByIndex := slices.Clone(stdRecords)
	sort.SliceStable(stdStableByIndex, func(i, j int) bool { return stdStableByIndex[i].Key < stdStableByIndex[j].Key })
	spb.SliceStable(spbStableByIndex, func(i, j int) bool { return spbStableByIndex[i].Key < spbStableByIndex[j].Key })
	fmt.Printf("sort.SliceStable: %v | spb.SliceStable: %v\n", stdStableByIndex, spbStableByIndex)
	fmt.Printf("sorted checks: std=%v spb=%v\n", sort.SliceIsSorted(stdByIndex, stdLess), spb.SliceIsSorted(spbByIndex, spbLess))

	// Legacy sort.Interface and its helpers.
	stdInterface := sort.IntSlice{4, 1, 3, 2}
	spbInterface := spb.IntSlice{4, 1, 3, 2}
	sort.Sort(stdInterface)
	spb.SortInterface(spbInterface)
	fmt.Printf("sort.Sort: %v | spb.SortInterface: %v\n", stdInterface, spbInterface)

	stdData := recordsByKey{{3, 0}, {1, 1}, {2, 2}}
	spbData := recordsByKey{{3, 0}, {1, 1}, {2, 2}}
	sort.Stable(stdData)
	spb.Stable(spbData)
	fmt.Printf("sort.Stable: %v | spb.Stable: %v\n", stdData, spbData)
	fmt.Printf("interface sorted checks: std=%v spb=%v\n", sort.IsSorted(stdData), spb.IsSortedInterface(spbData))

	stdReverseData := sort.IntSlice{1, 2, 3}
	spbReverseData := spb.IntSlice{1, 2, 3}
	stdReverse := sort.Reverse(stdReverseData)
	spbReverse := spb.Reverse(spbReverseData)
	sort.Sort(stdReverse)
	spb.SortInterface(spbReverse)
	fmt.Printf("reverse order: std=%v | spb=%v\n", stdReverseData, spbReverseData)

	// Binary search and three-way Find.
	values := []int{1, 3, 5, 7, 9}
	fmt.Printf("search 6 insertion index: std=%d spb=%d\n", sort.SearchInts(values, 6), spb.SearchInts(values, 6))
	fmt.Printf("search helper checks: ints=%v/%v floats=%d/%d strings=%d/%d generic=%d/%d\n",
		sort.IntsAreSorted(values), spb.IntsAreSorted(values),
		sort.SearchFloat64s([]float64{1, 3, 5}, 4), spb.SearchFloat64s([]float64{1, 3, 5}, 4),
		sort.SearchStrings([]string{"a", "c", "e"}, "d"), spb.SearchStrings([]string{"a", "c", "e"}, "d"),
		sort.Search(len(values), func(i int) bool { return values[i] >= 6 }), spb.Search(len(values), func(i int) bool { return values[i] >= 6 }))
	fmt.Printf("typed wrapper searches: int=%d/%d float=%d/%d string=%d/%d\n",
		sort.IntSlice(values).Search(6), spb.IntSlice(values).Search(6),
		sort.Float64Slice{1, 3, 5}.Search(4), spb.Float64Slice{1, 3, 5}.Search(4),
		sort.StringSlice{"a", "c", "e"}.Search("d"), spb.StringSlice{"a", "c", "e"}.Search("d"))
	stdIndex, stdFound := sort.Find(len(values), func(i int) int { return cmp.Compare(7, values[i]) })
	spbIndex, spbFound := spb.Find(len(values), func(i int) int { return cmp.Compare(7, values[i]) })
	fmt.Printf("find 7: std=(%d,%v) spb=(%d,%v)\n", stdIndex, stdFound, spbIndex, spbFound)

	// slices sortedness and search helpers.
	fmt.Printf("slices sorted: std=%v spb=%v; comparator sorted: std=%v spb=%v\n",
		slices.IsSorted(values), spb.IsSorted(values),
		slices.IsSortedFunc(stdRecords, func(a, b record) int { return cmp.Compare(a.Key, b.Key) }),
		spb.IsSortedFunc(spbRecords, func(a, b record) int { return cmp.Compare(a.Key, b.Key) }))
}

type benchmarkCase struct {
	name string
	std  func([]int)
	fast func([]int)
}

func runBenchmarks() {
	const n = 4096
	patterns := map[string][]int{
		"random":     makeData(n, "random"),
		"sorted":     makeData(n, "sorted"),
		"reverse":    makeData(n, "reverse"),
		"duplicates": makeData(n, "duplicates"),
	}
	cases := []benchmarkCase{
		{"slices.Sort / spb.Sort", func(x []int) { slices.Sort(x) }, func(x []int) { spb.Sort(x) }},
		{"sort.Ints / spb.Ints", sort.Ints, spb.Ints},
		{"sort.Slice / spb.Slice", func(x []int) { sort.Slice(x, func(i, j int) bool { return x[i] < x[j] }) }, func(x []int) { spb.Slice(x, func(i, j int) bool { return x[i] < x[j] }) }},
		{"SliceStable / spb", func(x []int) { sort.SliceStable(x, func(i, j int) bool { return x[i] < x[j] }) }, func(x []int) { spb.SliceStable(x, func(i, j int) bool { return x[i] < x[j] }) }},
		{"sort.Sort / spb", func(x []int) { sort.Sort(sort.IntSlice(x)) }, func(x []int) { spb.SortInterface(spb.IntSlice(x)) }},
		{"sort.Stable / spb", func(x []int) { sort.Stable(sort.IntSlice(x)) }, func(x []int) { spb.Stable(spb.IntSlice(x)) }},
	}

	fmt.Printf("\nBenchmarks (n=%d, input copy excluded, median of repeated batches)\n", n)
	fmt.Printf("%-18s %-12s %12s %12s %10s\n", "API", "input", "standard", "spb", "spb speedup")
	for pattern, base := range patterns {
		for _, c := range cases {
			std := benchmarkSort(base, c.std)
			fast := benchmarkSort(base, c.fast)
			if !std.sorted || !fast.sorted {
				panic("benchmark sort returned unsorted data")
			}
			factor := float64(std.ns) / float64(fast.ns)
			fmt.Printf("%-18s %-12s %9.1f µs %9.1f µs %9.2fx\n", c.name, pattern, float64(std.ns)/1000, float64(fast.ns)/1000, factor)
		}
	}
	runOrderedTypeBenchmarks(n)
	runComparatorBenchmarks(n)
	fmt.Println("Speedup above 1.00x means spb was faster for that run; results depend on Go version and hardware.")
}

func runOrderedTypeBenchmarks(n int) {
	fmt.Printf("\nGeneric ordered types (n=%d, random input)\n", n)
	ints := makeData(n, "random")
	floats := make([]float64, n)
	strings := make([]string, n)
	for i, v := range ints {
		floats[i] = float64(v)
		strings[i] = fmt.Sprintf("k%08d", v)
	}
	benchOrderedPair("float64", floats, func(x []float64) { slices.Sort(x) }, func(x []float64) { spb.Sort(x) })
	benchOrderedPair("string", strings, func(x []string) { slices.Sort(x) }, func(x []string) { spb.Sort(x) })
}

func benchOrderedPair[T cmp.Ordered](name string, base []T, std, fast func([]T)) {
	stdTime, stdOK := benchmarkOrdered(base, std)
	fastTime, fastOK := benchmarkOrdered(base, fast)
	fmt.Printf("%-18s standard=%8.1f µs spb=%8.1f µs speedup=%5.2fx valid=%v/%v\n",
		name, float64(stdTime)/1000, float64(fastTime)/1000,
		float64(stdTime)/float64(fastTime), stdOK, fastOK)
}

func benchmarkOrdered[T cmp.Ordered](base []T, sortFn func([]T)) (int64, bool) {
	const rounds, batch = 7, 15
	timings := make([]int64, rounds)
	var sorted bool
	for r := range timings {
		work := make([][]T, batch)
		for i := range work {
			work[i] = slices.Clone(base)
		}
		start := time.Now()
		for _, data := range work {
			sortFn(data)
		}
		timings[r] = time.Since(start).Nanoseconds() / batch
		sorted = spb.IsSorted(work[len(work)-1])
	}
	slices.Sort(timings)
	return timings[len(timings)/2], sorted
}

func runComparatorBenchmarks(n int) {
	base := make([]record, n)
	ints := makeData(n, "random")
	for i, v := range ints {
		base[i] = record{Key: v, Seq: i}
	}
	compare := func(a, b record) int { return cmp.Compare(a.Key, b.Key) }
	std, stdOK := benchmarkRecords(base, func(x []record) { slices.SortFunc(x, compare) })
	fast, fastOK := benchmarkRecords(base, func(x []record) { spb.SortFunc(x, compare) })
	fmt.Printf("\nComparator sort (record, n=%d): standard=%8.1f µs spb=%8.1f µs speedup=%5.2fx valid=%v/%v\n",
		n, float64(std)/1000, float64(fast)/1000, float64(std)/float64(fast), stdOK, fastOK)
}

func benchmarkRecords(base []record, sortFn func([]record)) (int64, bool) {
	const rounds, batch = 7, 15
	timings := make([]int64, rounds)
	var sorted bool
	compare := func(a, b record) int { return cmp.Compare(a.Key, b.Key) }
	for r := range timings {
		work := make([][]record, batch)
		for i := range work {
			work[i] = slices.Clone(base)
		}
		start := time.Now()
		for _, data := range work {
			sortFn(data)
		}
		timings[r] = time.Since(start).Nanoseconds() / batch
		sorted = spb.IsSortedFunc(work[len(work)-1], compare)
	}
	slices.Sort(timings)
	return timings[len(timings)/2], sorted
}

type benchResult struct {
	ns     int64
	sorted bool
}

func benchmarkSort(base []int, sortFn func([]int)) benchResult {
	var last []int
	const rounds, batch = 7, 15
	timings := make([]int64, rounds)
	for r := 0; r < rounds; r++ {
		work := make([][]int, batch)
		for i := range work {
			work[i] = append([]int(nil), base...)
		}
		start := time.Now()
		for _, data := range work {
			sortFn(data)
		}
		timings[r] = time.Since(start).Nanoseconds() / batch
		last = work[len(work)-1]
	}
	slices.Sort(timings)
	return benchResult{ns: timings[len(timings)/2], sorted: spb.IsSorted(last)}
}

func makeData(n int, pattern string) []int {
	x := make([]int, n)
	r := rand.New(rand.NewSource(20261228))
	for i := range x {
		switch pattern {
		case "random":
			x[i] = r.Intn(n * 8)
		case "sorted":
			x[i] = i
		case "reverse":
			x[i] = n - i
		case "duplicates":
			x[i] = r.Intn(16)
		}
	}
	return x
}
