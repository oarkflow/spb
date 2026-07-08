package spb

import (
	"cmp"
	"math/rand"
	"slices"
	"sort"
	"testing"
)

var sinkInts []int
var sinkRecords []record

func makeInts(n int) []int {
	r := rand.New(rand.NewSource(42))
	x := make([]int, n)
	for i := range x {
		x[i] = r.Int()
	}
	return x
}

func makeDupInts(n int) []int {
	r := rand.New(rand.NewSource(43))
	x := make([]int, n)
	for i := range x {
		x[i] = r.Intn(16)
	}
	return x
}

func makeRecords(n int) []record {
	r := rand.New(rand.NewSource(44))
	x := make([]record, n)
	for i := range x {
		x[i] = record{Key: r.Int(), Seq: i}
	}
	return x
}

func BenchmarkSortInt1K(b *testing.B) {
	base := makeInts(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]int(nil), base...)
		b.StartTimer()
		Sort(x)
		b.StopTimer()
		sinkInts = x
	}
}

func BenchmarkSlicesSortInt1K(b *testing.B) {
	base := makeInts(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]int(nil), base...)
		b.StartTimer()
		slices.Sort(x)
		b.StopTimer()
		sinkInts = x
	}
}

func BenchmarkSortIntDuplicates1K(b *testing.B) {
	base := makeDupInts(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]int(nil), base...)
		b.StartTimer()
		Sort(x)
		b.StopTimer()
		sinkInts = x
	}
}

func BenchmarkSlicesSortIntDuplicates1K(b *testing.B) {
	base := makeDupInts(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]int(nil), base...)
		b.StartTimer()
		slices.Sort(x)
		b.StopTimer()
		sinkInts = x
	}
}

func BenchmarkSortFuncRecord1K(b *testing.B) {
	base := makeRecords(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]record(nil), base...)
		b.StartTimer()
		SortFunc(x, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
		b.StopTimer()
		sinkRecords = x
	}
}

func BenchmarkSlicesSortFuncRecord1K(b *testing.B) {
	base := makeRecords(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]record(nil), base...)
		b.StartTimer()
		slices.SortFunc(x, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
		b.StopTimer()
		sinkRecords = x
	}
}

func BenchmarkSliceRecord1K(b *testing.B) {
	base := makeRecords(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]record(nil), base...)
		b.StartTimer()
		Slice(x, func(i, j int) bool { return x[i].Key < x[j].Key })
		b.StopTimer()
		sinkRecords = x
	}
}

func BenchmarkSortSliceRecord1K(b *testing.B) {
	base := makeRecords(1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		x := append([]record(nil), base...)
		b.StartTimer()
		sort.Slice(x, func(i, j int) bool { return x[i].Key < x[j].Key })
		b.StopTimer()
		sinkRecords = x
	}
}
