package spb

import "sort"

func pdqSlice[T any](x []T, lo, hi, depth int, less func(i, j int) bool) {
	for hi-lo > insertionThreshold {
		if depth == 0 {
			heapSlice(x, lo, hi, less)
			return
		}
		depth--
		pivot := choosePivotSlice(x, lo, hi, less)
		lt, gt := partitionSlice(x, lo, hi, pivot, less)
		if lt-lo < hi-gt {
			pdqSlice(x, lo, lt, depth, less)
			lo = gt
		} else {
			pdqSlice(x, gt, hi, depth, less)
			hi = lt
		}
	}
	if hi-lo > 1 {
		insertionSlice(x, lo, hi, less)
	}
}

func choosePivotSlice[T any](x []T, lo, hi int, less func(i, j int) bool) int {
	n := hi - lo
	mid := lo + n/2
	if n >= nintherThreshold {
		s := n / 8
		m1 := median3Slice(x, lo, lo+s, lo+2*s, less)
		m2 := median3Slice(x, mid-s, mid, mid+s, less)
		m3 := median3Slice(x, hi-1-2*s, hi-1-s, hi-1, less)
		return median3Slice(x, m1, m2, m3, less)
	}
	return median3Slice(x, lo, mid, hi-1, less)
}

func median3Slice[T any](x []T, a, b, c int, less func(i, j int) bool) int {
	if less(b, a) {
		x[a], x[b] = x[b], x[a]
	}
	if less(c, b) {
		x[b], x[c] = x[c], x[b]
		if less(b, a) {
			x[a], x[b] = x[b], x[a]
		}
	}
	return b
}

// partitionSlice keeps pivot fixed at lo while comparing by index. This avoids
// the classic bug where less(i, pivotIdx) starts comparing against a different
// value after pivot swaps.
func partitionSlice[T any](x []T, lo, hi, pivotIdx int, less func(i, j int) bool) (int, int) {
	x[lo], x[pivotIdx] = x[pivotIdx], x[lo]
	pivot := lo
	lt, i, gt := lo+1, lo+1, hi-1
	for i <= gt {
		if less(i, pivot) {
			x[lt], x[i] = x[i], x[lt]
			lt++
			i++
		} else if less(pivot, i) {
			x[i], x[gt] = x[gt], x[i]
			gt--
		} else {
			i++
		}
	}
	lt--
	x[lo], x[lt] = x[lt], x[lo]
	return lt, gt + 1
}

func insertionSlice[T any](x []T, lo, hi int, less func(i, j int) bool) {
	for i := lo + 1; i < hi; i++ {
		for j := i; j > lo && less(j, j-1); j-- {
			x[j], x[j-1] = x[j-1], x[j]
		}
	}
}

func heapSlice[T any](x []T, lo, hi int, less func(i, j int) bool) {
	n := hi - lo
	for i := n/2 - 1; i >= 0; i-- {
		siftDownSlice(x, lo, i, n, less)
	}
	for i := n - 1; i > 0; i-- {
		x[lo], x[lo+i] = x[lo+i], x[lo]
		siftDownSlice(x, lo, 0, i, less)
	}
}

func siftDownSlice[T any](x []T, off, root, n int, less func(i, j int) bool) {
	for {
		child := root*2 + 1
		if child >= n {
			return
		}
		if child+1 < n && less(off+child, off+child+1) {
			child++
		}
		if !less(off+root, off+child) {
			return
		}
		x[off+root], x[off+child] = x[off+child], x[off+root]
		root = child
	}
}

func pdqInterface(data sort.Interface, lo, hi, depth int) {
	for hi-lo > insertionThreshold {
		if depth == 0 {
			heapInterface(data, lo, hi)
			return
		}
		depth--
		pivot := choosePivotInterface(data, lo, hi)
		lt, gt := partitionInterface(data, lo, hi, pivot)
		if lt-lo < hi-gt {
			pdqInterface(data, lo, lt, depth)
			lo = gt
		} else {
			pdqInterface(data, gt, hi, depth)
			hi = lt
		}
	}
	if hi-lo > 1 {
		insertionInterface(data, lo, hi)
	}
}

func choosePivotInterface(data sort.Interface, lo, hi int) int {
	n := hi - lo
	mid := lo + n/2
	if n >= nintherThreshold {
		s := n / 8
		m1 := median3Interface(data, lo, lo+s, lo+2*s)
		m2 := median3Interface(data, mid-s, mid, mid+s)
		m3 := median3Interface(data, hi-1-2*s, hi-1-s, hi-1)
		return median3Interface(data, m1, m2, m3)
	}
	return median3Interface(data, lo, mid, hi-1)
}

func median3Interface(data sort.Interface, a, b, c int) int {
	if data.Less(b, a) {
		data.Swap(a, b)
	}
	if data.Less(c, b) {
		data.Swap(b, c)
		if data.Less(b, a) {
			data.Swap(a, b)
		}
	}
	return b
}

func partitionInterface(data sort.Interface, lo, hi, pivotIdx int) (int, int) {
	data.Swap(lo, pivotIdx)
	pivot := lo
	lt, i, gt := lo+1, lo+1, hi-1
	for i <= gt {
		if data.Less(i, pivot) {
			data.Swap(lt, i)
			lt++
			i++
		} else if data.Less(pivot, i) {
			data.Swap(i, gt)
			gt--
		} else {
			i++
		}
	}
	lt--
	data.Swap(lo, lt)
	return lt, gt + 1
}

func insertionInterface(data sort.Interface, lo, hi int) {
	for i := lo + 1; i < hi; i++ {
		for j := i; j > lo && data.Less(j, j-1); j-- {
			data.Swap(j, j-1)
		}
	}
}

func heapInterface(data sort.Interface, lo, hi int) {
	n := hi - lo
	for i := n/2 - 1; i >= 0; i-- {
		siftDownInterface(data, lo, i, n)
	}
	for i := n - 1; i > 0; i-- {
		data.Swap(lo, lo+i)
		siftDownInterface(data, lo, 0, i)
	}
}

func siftDownInterface(data sort.Interface, off, root, n int) {
	for {
		child := root*2 + 1
		if child >= n {
			return
		}
		if child+1 < n && data.Less(off+child, off+child+1) {
			child++
		}
		if !data.Less(off+root, off+child) {
			return
		}
		data.Swap(off+root, off+child)
		root = child
	}
}
