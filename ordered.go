package spb

import "cmp"

func pdqOrdered[T cmp.Ordered](x []T, lo, hi, depth int) {
	for hi-lo > insertionThreshold {
		if depth == 0 {
			heapOrdered(x, lo, hi)
			return
		}
		depth--

		pivot := choosePivotOrdered(x, lo, hi)
		lt, gt := partitionOrdered(x, lo, hi, pivot)

		// Sort smaller partition first, iterate on larger partition.
		if lt-lo < hi-gt {
			pdqOrdered(x, lo, lt, depth)
			lo = gt
		} else {
			pdqOrdered(x, gt, hi, depth)
			hi = lt
		}
	}
	if hi-lo > 1 {
		insertionOrdered(x, lo, hi)
	}
}

func choosePivotOrdered[T cmp.Ordered](x []T, lo, hi int) int {
	n := hi - lo
	mid := lo + n/2
	if n >= nintherThreshold {
		s := n / 8
		m1 := median3Ordered(x, lo, lo+s, lo+2*s)
		m2 := median3Ordered(x, mid-s, mid, mid+s)
		m3 := median3Ordered(x, hi-1-2*s, hi-1-s, hi-1)
		return median3Ordered(x, m1, m2, m3)
	}
	return median3Ordered(x, lo, mid, hi-1)
}

func median3Ordered[T cmp.Ordered](x []T, a, b, c int) int {
	if cmp.Less(x[b], x[a]) {
		a, b = b, a
	}
	if cmp.Less(x[c], x[b]) {
		b, c = c, b
		if cmp.Less(x[b], x[a]) {
			a, b = b, a
		}
	}
	return b
}

func partitionOrdered[T cmp.Ordered](x []T, lo, hi, pivotIdx int) (int, int) {
	pivot := x[pivotIdx]
	x[lo], x[pivotIdx] = x[pivotIdx], x[lo]
	lt, i, gt := lo, lo+1, hi-1
	for i <= gt {
		if cmp.Less(x[i], pivot) {
			x[lt], x[i] = x[i], x[lt]
			lt++
			i++
		} else if cmp.Less(pivot, x[i]) {
			x[i], x[gt] = x[gt], x[i]
			gt--
		} else {
			i++
		}
	}
	return lt, gt + 1
}

func insertionOrdered[T cmp.Ordered](x []T, lo, hi int) {
	for i := lo + 1; i < hi; i++ {
		v := x[i]
		if !cmp.Less(v, x[i-1]) {
			continue
		}
		j := i - 1
		for ; j >= lo && cmp.Less(v, x[j]); j-- {
			x[j+1] = x[j]
		}
		x[j+1] = v
	}
}

func heapOrdered[T cmp.Ordered](x []T, lo, hi int) {
	n := hi - lo
	for i := n/2 - 1; i >= 0; i-- {
		siftDownOrdered(x, lo, i, n)
	}
	for i := n - 1; i > 0; i-- {
		x[lo], x[lo+i] = x[lo+i], x[lo]
		siftDownOrdered(x, lo, 0, i)
	}
}

func siftDownOrdered[T cmp.Ordered](x []T, off, root, n int) {
	for {
		child := root*2 + 1
		if child >= n {
			return
		}
		if child+1 < n && cmp.Less(x[off+child], x[off+child+1]) {
			child++
		}
		if !cmp.Less(x[off+root], x[off+child]) {
			return
		}
		x[off+root], x[off+child] = x[off+child], x[off+root]
		root = child
	}
}
