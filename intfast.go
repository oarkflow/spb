package spb

func sortInts(x []int) {
	n := len(x)
	if n < 2 {
		return
	}
	if n <= insertionThreshold {
		insertionInts(x, 0, n)
		return
	}
	if presortedInts(x) {
		return
	}
	if sampleDuplicateHeavyInts(x, 0, n) {
		pdqInts3(x, 0, n, maxDepth(n))
	} else {
		pdqInts2(x, 0, n, maxDepth(n))
	}
}

func presortedInts(x []int) bool {
	n := len(x)
	asc := true
	for i := 1; i < n; i++ {
		if x[i] < x[i-1] {
			asc = false
			break
		}
	}
	if asc {
		return true
	}
	desc := true
	for i := 1; i < n; i++ {
		if x[i-1] < x[i] {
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

func sampleDuplicateHeavyInts(x []int, lo, hi int) bool {
	n := hi - lo
	if n < 64 {
		return false
	}
	step := n / 16
	if step < 1 {
		step = 1
	}
	var vals [16]int
	unique := 0
	dups := 0
	for k, seen := lo, 0; k < hi && seen < 16; k, seen = k+step, seen+1 {
		v := x[k]
		found := false
		for i := 0; i < unique; i++ {
			if vals[i] == v {
				found = true
				dups++
				break
			}
		}
		if !found {
			vals[unique] = v
			unique++
		}
	}
	return dups >= 2 || unique <= 12
}

func pdqInts2(x []int, lo, hi, depth int) {
	for hi-lo > insertionThreshold {
		if depth == 0 {
			heapInts(x, lo, hi)
			return
		}
		depth--
		p := choosePivotInts(x, lo, hi)
		m := partitionIntsHoare(x, lo, hi, p)
		if m-lo < hi-m {
			pdqInts2(x, lo, m, depth)
			lo = m
		} else {
			pdqInts2(x, m, hi, depth)
			hi = m
		}
	}
	if hi-lo > 1 {
		insertionInts(x, lo, hi)
	}
}

func pdqInts3(x []int, lo, hi, depth int) {
	for hi-lo > insertionThreshold {
		if depth == 0 {
			heapInts(x, lo, hi)
			return
		}
		depth--
		p := choosePivotInts(x, lo, hi)
		lt, gt := partitionInts3(x, lo, hi, p)
		if lt-lo < hi-gt {
			pdqInts3(x, lo, lt, depth)
			lo = gt
		} else {
			pdqInts3(x, gt, hi, depth)
			hi = lt
		}
	}
	if hi-lo > 1 {
		insertionInts(x, lo, hi)
	}
}

func choosePivotInts(x []int, lo, hi int) int {
	n := hi - lo
	mid := lo + n/2
	if n >= nintherThreshold {
		s := n / 8
		m1 := median3Ints(x, lo, lo+s, lo+2*s)
		m2 := median3Ints(x, mid-s, mid, mid+s)
		m3 := median3Ints(x, hi-1-2*s, hi-1-s, hi-1)
		return median3Ints(x, m1, m2, m3)
	}
	return median3Ints(x, lo, mid, hi-1)
}
func median3Ints(x []int, a, b, c int) int {
	if x[b] < x[a] {
		a, b = b, a
	}
	if x[c] < x[b] {
		b, c = c, b
		if x[b] < x[a] {
			a, b = b, a
		}
	}
	return b
}

func partitionIntsHoare(x []int, lo, hi, p int) int {
	pv := x[p]
	i, j := lo, hi-1
	for {
		for x[i] < pv {
			i++
		}
		for pv < x[j] {
			j--
		}
		if i >= j {
			return i
		}
		x[i], x[j] = x[j], x[i]
		i++
		j--
	}
}
func partitionInts3(x []int, lo, hi, p int) (int, int) {
	pv := x[p]
	x[lo], x[p] = x[p], x[lo]
	lt, i, gt := lo+1, lo+1, hi-1
	for i <= gt {
		if x[i] < pv {
			x[lt], x[i] = x[i], x[lt]
			lt++
			i++
		} else if pv < x[i] {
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
func insertionInts(x []int, lo, hi int) {
	for i := lo + 1; i < hi; i++ {
		v := x[i]
		if v >= x[i-1] {
			continue
		}
		j := i - 1
		for ; j >= lo && v < x[j]; j-- {
			x[j+1] = x[j]
		}
		x[j+1] = v
	}
}
func heapInts(x []int, lo, hi int) {
	n := hi - lo
	for i := n/2 - 1; i >= 0; i-- {
		siftDownInts(x, lo, i, n)
	}
	for i := n - 1; i > 0; i-- {
		x[lo], x[lo+i] = x[lo+i], x[lo]
		siftDownInts(x, lo, 0, i)
	}
}
func siftDownInts(x []int, off, root, n int) {
	for {
		child := root*2 + 1
		if child >= n {
			return
		}
		if child+1 < n && x[off+child] < x[off+child+1] {
			child++
		}
		if x[off+root] >= x[off+child] {
			return
		}
		x[off+root], x[off+child] = x[off+child], x[off+root]
		root = child
	}
}
