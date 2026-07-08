package spb

import (
	"cmp"
	"slices"
	"testing"
)

func FuzzSortOrdered(f *testing.F) {
	f.Add([]byte{3, 1, 2, 1, 0, 255})
	f.Fuzz(func(t *testing.T, b []byte) {
		got := make([]int, len(b))
		for i, v := range b {
			got[i] = int(int8(v))
		}
		want := append([]int(nil), got...)
		Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("got %v want %v", got, want)
		}
	})
}

func FuzzSortFuncStructs(f *testing.F) {
	f.Add([]byte{9, 2, 3, 2, 1, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		got := make([]record, len(b))
		for i, v := range b {
			got[i] = record{Key: int(v % 13), Seq: i}
		}
		SortFunc(got, func(a, b record) int { return cmp.Compare(a.Key, b.Key) })
		if !IsSortedFunc(got, func(a, b record) int { return cmp.Compare(a.Key, b.Key) }) {
			t.Fatalf("not sorted")
		}
	})
}

func FuzzSlice(f *testing.F) {
	f.Add([]byte{5, 4, 4, 3, 1})
	f.Fuzz(func(t *testing.T, b []byte) {
		got := make([]record, len(b))
		for i, v := range b {
			got[i] = record{Key: int(v % 17), Seq: i}
		}
		Slice(got, func(i, j int) bool { return got[i].Key < got[j].Key })
		if !IsSliceSorted(got, func(i, j int) bool { return got[i].Key < got[j].Key }) {
			t.Fatalf("not sorted")
		}
	})
}
