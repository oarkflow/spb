package spb

import (
	"cmp"
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"testing"
)

type record struct {
	Key int
	Seq int
}

type comparableInt int

func (c comparableInt) Compare(o comparableInt) int {
	if c < o {
		return -1
	}
	if c > o {
		return 1
	}
	return 0
}

func patterns(n int) [][]int {
	base := make([]int, n)
	for i := range base {
		base[i] = i
	}
	r := rand.New(rand.NewSource(int64(n*17 + 3)))
	random := append([]int(nil), base...)
	r.Shuffle(n, func(i, j int) { random[i], random[j] = random[j], random[i] })
	rev := append([]int(nil), base...)
	reverse(rev)
	dups := make([]int, n)
	for i := range dups {
		dups[i] = r.Intn(9) - 4
	}
	near := append([]int(nil), base...)
	for i := 0; i < n/50+1 && n > 1; i++ {
		a, b := r.Intn(n), r.Intn(n)
		near[a], near[b] = near[b], near[a]
	}
	all := make([]int, n)
	for i := range all {
		all[i] = 7
	}
	return [][]int{base, random, rev, dups, near, all}
}

func TestSortOrderedMatchesSlicesSort(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 8, 16, 17, 24, 25, 64, 127, 128, 257, 1024, 4097} {
		for pi, p := range patterns(n) {
			got := append([]int(nil), p...)
			want := append([]int(nil), p...)
			Sort(got)
			slices.Sort(want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("n=%d pattern=%d got not sorted/equal", n, pi)
			}
			if !IsSorted(got) {
				t.Fatalf("n=%d pattern=%d IsSorted false", n, pi)
			}
		}
	}
}

func TestSortStrings(t *testing.T) {
	got := []string{"z", "a", "", "aa", "b", "a"}
	want := append([]string(nil), got...)
	Sort(got)
	slices.Sort(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestSortFuncStructs(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for _, n := range []int{0, 1, 2, 15, 25, 100, 1000} {
		got := make([]record, n)
		for i := range got {
			got[i] = record{Key: r.Intn(23) - 11, Seq: i}
		}
		want := append([]record(nil), got...)
		SortFunc(got, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
		slices.SortFunc(want, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
		for i := range got {
			if got[i].Key != want[i].Key {
				t.Fatalf("n=%d got[%d]=%v want=%v", n, i, got[i], want[i])
			}
		}
		if !IsSortedFunc(got, func(a, b record) int { return cmp.Compare(a.Key, b.Key) }) {
			t.Fatalf("not sorted n=%d", n)
		}
	}
}

func TestSortStableFuncPreservesOrder(t *testing.T) {
	x := make([]record, 1000)
	for i := range x {
		x[i] = record{Key: i % 13, Seq: i}
	}
	SortStableFunc(x, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
	if !IsSortedFunc(x, func(a, b record) int { return cmp.Compare(a.Key, b.Key) }) {
		t.Fatal("not sorted")
	}
	lastSeq := make(map[int]int)
	for _, v := range x {
		if prev, ok := lastSeq[v.Key]; ok && v.Seq < prev {
			t.Fatalf("stability violated for key %d", v.Key)
		}
		lastSeq[v.Key] = v.Seq
	}
}

func TestSliceNearSortedRegression(t *testing.T) {
	n := 1936
	r := rand.New(rand.NewSource(1))
	x := make([]record, n)
	for i := range x {
		x[i] = record{Key: i, Seq: i}
	}
	for i := 0; i < 15; i++ {
		a, b := r.Intn(n), r.Intn(n)
		x[a], x[b] = x[b], x[a]
	}
	Slice(x, func(i, j int) bool { return x[i].Key < x[j].Key })
	if !IsSliceSorted(x, func(i, j int) bool { return x[i].Key < x[j].Key }) {
		t.Fatalf("Slice failed near-sorted regression")
	}
}

func TestSliceMatchesSortSlice(t *testing.T) {
	for _, n := range []int{0, 1, 2, 16, 17, 64, 257, 2048} {
		for _, p := range patterns(n) {
			got := make([]record, len(p))
			want := make([]record, len(p))
			for i, v := range p {
				got[i] = record{Key: v, Seq: i}
				want[i] = got[i]
			}
			Slice(got, func(i, j int) bool { return got[i].Key < got[j].Key })
			sort.Slice(want, func(i, j int) bool { return want[i].Key < want[j].Key })
			if !IsSliceSorted(got, func(i, j int) bool { return got[i].Key < got[j].Key }) {
				t.Fatalf("not sorted n=%d", n)
			}
		}
	}
}

func TestSliceStablePreservesOrder(t *testing.T) {
	x := make([]record, 1000)
	for i := range x {
		x[i] = record{Key: i % 17, Seq: i}
	}
	SliceStable(x, func(i, j int) bool { return x[i].Key < x[j].Key })
	if !IsSliceSorted(x, func(i, j int) bool { return x[i].Key < x[j].Key }) {
		t.Fatal("not sorted")
	}
	last := make(map[int]int)
	for _, v := range x {
		if prev, ok := last[v.Key]; ok && v.Seq < prev {
			t.Fatalf("stability violated")
		}
		last[v.Key] = v.Seq
	}
}

func TestComparable(t *testing.T) {
	x := []comparableInt{5, 1, 3, 1, 2}
	SortComparable(x)
	if !IsSortedComparable(x) {
		t.Fatalf("not sorted: %v", x)
	}
}

func TestSearchHelpers(t *testing.T) {
	x := []int{1, 3, 5, 7}
	if SearchInts(x, 4) != 2 {
		t.Fatal("SearchInts")
	}
	if SearchStrings([]string{"a", "c"}, "b") != 1 {
		t.Fatal("SearchStrings")
	}
	if SearchFloat64s([]float64{1, 3}, 2) != 1 {
		t.Fatal("SearchFloat64s")
	}
}
