package spb

func pdqFunc[T any](x []T, lo, hi, depth int, compare func(a, b T) int) {
	for hi-lo > insertionThreshold {
		if depth == 0 {
			heapFunc(x, lo, hi, compare)
			return
		}
		depth--
		pivot := choosePivotFunc(x, lo, hi, compare)
		lt, gt := partitionFunc(x, lo, hi, pivot, compare)
		if lt-lo < hi-gt {
			pdqFunc(x, lo, lt, depth, compare)
			lo = gt
		} else {
			pdqFunc(x, gt, hi, depth, compare)
			hi = lt
		}
	}
	if hi-lo > 1 {
		insertionFunc(x, lo, hi, compare)
	}
}

func choosePivotFunc[T any](x []T, lo, hi int, compare func(a, b T) int) int {
	n := hi - lo
	mid := lo + n/2
	if n >= nintherThreshold {
		s := n / 8
		m1 := median3Func(x, lo, lo+s, lo+2*s, compare)
		m2 := median3Func(x, mid-s, mid, mid+s, compare)
		m3 := median3Func(x, hi-1-2*s, hi-1-s, hi-1, compare)
		return median3Func(x, m1, m2, m3, compare)
	}
	return median3Func(x, lo, mid, hi-1, compare)
}

func median3Func[T any](x []T, a, b, c int, compare func(a, b T) int) int {
	if compare(x[b], x[a]) < 0 {
		a, b = b, a
	}
	if compare(x[c], x[b]) < 0 {
		b, c = c, b
		if compare(x[b], x[a]) < 0 {
			a, b = b, a
		}
	}
	return b
}

func partitionFunc[T any](x []T, lo, hi, pivotIdx int, compare func(a, b T) int) (int, int) {
	pivot := x[pivotIdx]
	x[lo], x[pivotIdx] = x[pivotIdx], x[lo]
	lt, i, gt := lo, lo+1, hi-1
	for i <= gt {
		c := compare(x[i], pivot)
		if c < 0 {
			x[lt], x[i] = x[i], x[lt]
			lt++
			i++
		} else if c > 0 {
			x[i], x[gt] = x[gt], x[i]
			gt--
		} else {
			i++
		}
	}
	return lt, gt + 1
}

func insertionFunc[T any](x []T, lo, hi int, compare func(a, b T) int) {
	for i := lo + 1; i < hi; i++ {
		v := x[i]
		if compare(v, x[i-1]) >= 0 {
			continue
		}
		j := i - 1
		for ; j >= lo && compare(v, x[j]) < 0; j-- {
			x[j+1] = x[j]
		}
		x[j+1] = v
	}
}

func heapFunc[T any](x []T, lo, hi int, compare func(a, b T) int) {
	n := hi - lo
	for i := n/2 - 1; i >= 0; i-- {
		siftDownFunc(x, lo, i, n, compare)
	}
	for i := n - 1; i > 0; i-- {
		x[lo], x[lo+i] = x[lo+i], x[lo]
		siftDownFunc(x, lo, 0, i, compare)
	}
}

func siftDownFunc[T any](x []T, off, root, n int, compare func(a, b T) int) {
	for {
		child := root*2 + 1
		if child >= n {
			return
		}
		if child+1 < n && compare(x[off+child], x[off+child+1]) < 0 {
			child++
		}
		if compare(x[off+root], x[off+child]) >= 0 {
			return
		}
		x[off+root], x[off+child] = x[off+child], x[off+root]
		root = child
	}
}

func stableFunc[T any](x, buf []T, lo, hi int, compare func(a, b T) int) {
	if hi-lo <= insertionThreshold {
		insertionFunc(x, lo, hi, compare)
		return
	}
	mid := lo + (hi-lo)/2
	stableFunc(x, buf, lo, mid, compare)
	stableFunc(x, buf, mid, hi, compare)
	if compare(x[mid], x[mid-1]) >= 0 {
		return
	}
	i, j, k := lo, mid, lo
	for i < mid && j < hi {
		if compare(x[j], x[i]) < 0 {
			buf[k] = x[j]
			j++
		} else {
			buf[k] = x[i]
			i++
		}
		k++
	}
	for i < mid {
		buf[k] = x[i]
		i++
		k++
	}
	for j < hi {
		buf[k] = x[j]
		j++
		k++
	}
	copy(x[lo:hi], buf[lo:hi])
}

func stableIndex(idx, tmp []int, lo, hi int, less func(i, j int) bool) {
	if hi-lo <= insertionThreshold {
		for i := lo + 1; i < hi; i++ {
			v := idx[i]
			j := i - 1
			for ; j >= lo && less(v, idx[j]); j-- {
				idx[j+1] = idx[j]
			}
			idx[j+1] = v
		}
		return
	}
	mid := lo + (hi-lo)/2
	stableIndex(idx, tmp, lo, mid, less)
	stableIndex(idx, tmp, mid, hi, less)
	if !less(idx[mid], idx[mid-1]) {
		return
	}
	i, j, k := lo, mid, lo
	for i < mid && j < hi {
		if less(idx[j], idx[i]) {
			tmp[k] = idx[j]
			j++
		} else {
			tmp[k] = idx[i]
			i++
		}
		k++
	}
	for i < mid {
		tmp[k] = idx[i]
		i++
		k++
	}
	for j < hi {
		tmp[k] = idx[j]
		j++
		k++
	}
	copy(idx[lo:hi], tmp[lo:hi])
}
