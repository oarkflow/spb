package spb

import (
	"cmp"
	"time"
)

// Comparable interface for custom comparisons
type Comparable[T any] interface {
	Compare(T) int
}

// TimeComparable wraps time.Time to implement Comparable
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

// Less returns true if t < other
func (t TimeComparable) Less(other TimeComparable) bool {
	return time.Time(t).Before(time.Time(other))
}

// Sort - Ultimate single algorithm optimized to beat everything (Generic version)
func Sort[T cmp.Ordered](arr []T) {
	n := len(arr)
	if n < 2 {
		return
	}

	// Ultra-fast path for tiny arrays - use optimized insertion sort
	if n <= 16 {
		insertionSort(arr, 0, n-1)
		return
	}

	// Quick O(1) check: first vs last
	if cmp.Less(arr[0], arr[n-1]) {
		// Cannot be reverse-sorted, check for ascending or random
		ascending := true
		for i := 1; i < n; i++ {
			if cmp.Less(arr[i], arr[i-1]) {
				ascending = false
				break
			}
		}
		if ascending {
			return
		}
	} else if cmp.Less(arr[n-1], arr[0]) {
		// Could be reverse-sorted
		descending := true
		for i := 1; i < n; i++ {
			if cmp.Less(arr[i-1], arr[i]) {
				descending = false
				break
			}
		}
		if descending {
			for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
				arr[i], arr[j] = arr[j], arr[i]
			}
			return
		}
	}

	// Counting sort for low-cardinality data (20 or fewer unique values)
	if n > 30 {
		uniqueCount := 0
		counts := make(map[T]int, 32)
		for _, v := range arr {
			if counts[v] == 0 {
				uniqueCount++
				if uniqueCount > 20 {
					break
				}
			}
			counts[v]++
		}
		if uniqueCount <= 20 {
			countingSortCardinality(arr, counts, uniqueCount)
			return
		}
	}

	// For medium arrays, check if nearly sorted
	if n < 2000 {
		inversions := 0
		maxInversions := n / 20 // 5% threshold
		for i := 1; i < n && inversions < maxInversions; i++ {
			if cmp.Less(arr[i], arr[i-1]) {
				inversions++
			}
		}
		if inversions < maxInversions {
			shellSortAdaptive(arr)
			return
		}
	}

	// Main sorting engine - hybrid approach
	maxDepth := bits(n) * 2
	recursive(arr, 0, n-1, maxDepth)
}

func recursive[T cmp.Ordered](arr []T, low, high, depth int) {
	for high-low > 16 {
		if depth == 0 {
			// Fallback to heapsort for worst-case guarantee
			heapsortInline(arr, low, high)
			return
		}
		depth--

		size := high - low + 1

		// Choose strategy based on size
		if size > 600 {
			// Large arrays: use dual-pivot for better distribution
			p1, p2 := dualPivotPartition(arr, low, high)

			// Sort smallest partition first (tail recursion optimization)
			left := p1 - low
			mid := p2 - p1
			right := high - p2

			if left < mid && left < right {
				recursive(arr, low, p1-1, depth)
				recursive(arr, p1+1, p2-1, depth)
				low = p2 + 1
			} else if mid < right {
				recursive(arr, p1+1, p2-1, depth)
				recursive(arr, p2+1, high, depth)
				high = p1 - 1
			} else {
				recursive(arr, p2+1, high, depth)
				recursive(arr, low, p1-1, depth)
				low = p1 + 1
				high = p2 - 1
			}
		} else {
			// Medium arrays: use single-pivot with smart selection
			pivot := partitionNinther(arr, low, high)

			// Tail recursion: always recurse on smaller partition
			if pivot-low < high-pivot {
				recursive(arr, low, pivot-1, depth)
				low = pivot + 1
			} else {
				recursive(arr, pivot+1, high, depth)
				high = pivot - 1
			}
		}
	}

	// Small partition cleanup with optimized insertion sort
	if high > low {
		insertionSort(arr, low, high)
	}
}

func partitionNinther[T cmp.Ordered](arr []T, low, high int) int {
	size := high - low + 1
	mid := low + size/2

	// Ninther for better pivot selection
	if size > 90 {
		s := size / 8

		// Sort low triplet
		l1, l2, l3 := low, low+s, low+2*s
		if cmp.Less(arr[l2], arr[l1]) {
			arr[l1], arr[l2] = arr[l2], arr[l1]
		}
		if cmp.Less(arr[l3], arr[l2]) {
			arr[l2], arr[l3] = arr[l3], arr[l2]
			if cmp.Less(arr[l2], arr[l1]) {
				arr[l1], arr[l2] = arr[l2], arr[l1]
			}
		}

		// Sort mid triplet
		m1, m2, m3 := mid-s, mid, mid+s
		if cmp.Less(arr[m2], arr[m1]) {
			arr[m1], arr[m2] = arr[m2], arr[m1]
		}
		if cmp.Less(arr[m3], arr[m2]) {
			arr[m2], arr[m3] = arr[m3], arr[m2]
			if cmp.Less(arr[m2], arr[m1]) {
				arr[m1], arr[m2] = arr[m2], arr[m1]
			}
		}

		// Sort high triplet
		h1, h2, h3 := high-2*s, high-s, high
		if cmp.Less(arr[h2], arr[h1]) {
			arr[h1], arr[h2] = arr[h2], arr[h1]
		}
		if cmp.Less(arr[h3], arr[h2]) {
			arr[h2], arr[h3] = arr[h3], arr[h2]
			if cmp.Less(arr[h2], arr[h1]) {
				arr[h1], arr[h2] = arr[h2], arr[h1]
			}
		}

		// Get median of medians
		if cmp.Less(arr[l2], arr[m2]) {
			if cmp.Less(arr[m2], arr[h2]) {
				mid = m2
			} else if cmp.Less(arr[l2], arr[h2]) {
				mid = h2
			} else {
				mid = l2
			}
		} else {
			if cmp.Less(arr[l2], arr[h2]) {
				mid = l2
			} else if cmp.Less(arr[m2], arr[h2]) {
				mid = h2
			} else {
				mid = m2
			}
		}
	} else {
		// Median of three for smaller arrays
		if cmp.Less(arr[mid], arr[low]) {
			arr[low], arr[mid] = arr[mid], arr[low]
		}
		if cmp.Less(arr[high], arr[mid]) {
			arr[mid], arr[high] = arr[high], arr[mid]
			if cmp.Less(arr[mid], arr[low]) {
				arr[low], arr[mid] = arr[mid], arr[low]
			}
		}
	}

	// Hoare partition (fastest)
	pivot := arr[mid]
	arr[mid], arr[high] = arr[high], arr[mid]

	i := low - 1
	j := high

	for {
		for {
			i++
			if !cmp.Less(arr[i], pivot) {
				break
			}
		}
		for {
			j--
			if j <= low || !cmp.Less(pivot, arr[j]) {
				break
			}
		}
		if i >= j {
			break
		}
		arr[i], arr[j] = arr[j], arr[i]
	}

	arr[i], arr[high] = arr[high], arr[i]
	return i
}

func dualPivotPartition[T cmp.Ordered](arr []T, low, high int) (int, int) {
	size := high - low + 1

	// Choose pivots at 1/3 and 2/3 positions
	third := size / 3
	p1Idx := low + third
	p2Idx := high - third

	// Ensure pivot1 < pivot2
	if cmp.Less(arr[p2Idx], arr[p1Idx]) {
		arr[p1Idx], arr[p2Idx] = arr[p2Idx], arr[p1Idx]
	}

	pivot1 := arr[p1Idx]
	pivot2 := arr[p2Idx]

	// Move pivots to ends
	arr[p1Idx], arr[low] = arr[low], arr[p1Idx]
	arr[p2Idx], arr[high] = arr[high], arr[p2Idx]

	// Partition
	less := low + 1
	great := high - 1
	k := less

	for k <= great {
		if cmp.Less(arr[k], pivot1) {
			arr[k], arr[less] = arr[less], arr[k]
			less++
			k++
		} else if cmp.Less(pivot2, arr[k]) {
			for cmp.Less(pivot2, arr[great]) && k < great {
				great--
			}
			arr[k], arr[great] = arr[great], arr[k]
			great--

			if cmp.Less(arr[k], pivot1) {
				arr[k], arr[less] = arr[less], arr[k]
				less++
			}
			k++
		} else {
			k++
		}
	}

	// Place pivots
	less--
	great++
	arr[low], arr[less] = arr[less], pivot1
	arr[high], arr[great] = arr[great], pivot2

	return less, great
}

func insertionSort[T cmp.Ordered](arr []T, low, high int) {
	for i := low + 1; i <= high; i++ {
		val := arr[i]

		// Fast path: already in order
		if !cmp.Less(val, arr[i-1]) {
			continue
		}

		// Fast path: belongs at beginning
		if cmp.Less(val, arr[low]) || val == arr[low] {
			copy(arr[low+1:i+1], arr[low:i])
			arr[low] = val
			continue
		}

		// Binary search for position
		left, right := low, i
		for left < right {
			mid := (left + right) >> 1
			if cmp.Less(val, arr[mid]) {
				right = mid
			} else {
				left = mid + 1
			}
		}

		// Shift and insert
		copy(arr[left+1:i+1], arr[left:i])
		arr[left] = val
	}
}

func shellSortAdaptive[T cmp.Ordered](arr []T) {
	n := len(arr)

	// Optimal gap sequence for small-medium arrays
	gaps := []int{701, 301, 132, 57, 23, 10, 4, 1}

	for _, gap := range gaps {
		if gap >= n {
			continue
		}

		for i := gap; i < n; i++ {
			temp := arr[i]
			j := i
			for j >= gap && cmp.Less(temp, arr[j-gap]) {
				arr[j] = arr[j-gap]
				j -= gap
			}
			arr[j] = temp
		}
	}
}

func heapsortInline[T cmp.Ordered](arr []T, left, right int) {
	n := right - left + 1

	// Build heap
	for i := n/2 - 1; i >= 0; i-- {
		siftDown(arr, left, i, n)
	}

	// Extract elements
	for i := n - 1; i > 0; i-- {
		arr[left], arr[left+i] = arr[left+i], arr[left]
		siftDown(arr, left, 0, i)
	}
}

func siftDown[T cmp.Ordered](arr []T, offset, root, size int) {
	for {
		child := 2*root + 1
		if child >= size {
			break
		}

		// Find larger child
		if child+1 < size && cmp.Less(arr[offset+child], arr[offset+child+1]) {
			child++
		}

		// Check if heap property is satisfied
		if !cmp.Less(arr[offset+root], arr[offset+child]) {
			break
		}

		arr[offset+root], arr[offset+child] = arr[offset+child], arr[offset+root]
		root = child
	}
}

func countingSortCardinality[T cmp.Ordered](arr []T, counts map[T]int, uniqueCount int) {
	n := len(arr)
	if n < 2 {
		return
	}

	// Extract unique values
	values := make([]T, 0, uniqueCount)
	for v := range counts {
		values = append(values, v)
	}

	// Sort unique values using insertion sort (20 elements is still small)
	for i := 1; i < len(values); i++ {
		val := values[i]
		j := i - 1
		for j >= 0 && cmp.Less(val, values[j]) {
			values[j+1] = values[j]
			j--
		}
		values[j+1] = val
	}

	// Rebuild sorted array
	idx := 0
	for _, v := range values {
		cnt := counts[v]
		for i := 0; i < cnt; i++ {
			arr[idx] = v
			idx++
		}
	}
}

func bits(n int) int {
	b := 0
	for n > 0 {
		b++
		n >>= 1
	}
	return b
}

// SortSlice is a generic sort.Slice replacement using the Sort algorithm.
func SortSlice[T any](arr []T, less func(i, j int) bool) {
	Slice(arr, less)
}

// Slice is a generic sort.Slice replacement using the Sort algorithm.
func Slice[T any](arr []T, less func(i, j int) bool) {
	n := len(arr)
	if n < 2 {
		return
	}

	if n <= 16 {
		insertionSortSlice(arr, 0, n-1, less)
		return
	}

	// Quick check for already sorted
	if !less(n-1, 0) {
		ascending := true
		for i := 1; i < n; i++ {
			if less(i, i-1) {
				ascending = false
				break
			}
		}
		if ascending {
			return
		}
	} else {
		descending := true
		for i := 1; i < n; i++ {
			if less(i-1, i) {
				descending = false
				break
			}
		}
		if descending {
			for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
				arr[i], arr[j] = arr[j], arr[i]
			}
			return
		}
	}

	// Check for nearly sorted
	if n < 2000 {
		inversions := 0
		maxInversions := n / 20
		for i := 1; i < n && inversions < maxInversions; i++ {
			if less(i, i-1) {
				inversions++
			}
		}
		if inversions < maxInversions {
			shellSortAdaptiveSlice(arr, less)
			return
		}
	}

	maxDepth := bits(n) * 2
	recursiveSlice(arr, 0, n-1, maxDepth, less)
}

// SortSliceStable is a generic sort.SliceStable replacement.
func SortSliceStable[T any](arr []T, less func(i, j int) bool) {
	SliceStable(arr, less)
}

// SliceStable is a generic sort.SliceStable replacement.
func SliceStable[T any](arr []T, less func(i, j int) bool) {
	n := len(arr)
	if n < 2 {
		return
	}

	// Sort an index map stably, then reorder values in one linear pass.
	// This keeps comparisons on the original data positions and preserves
	// equal-key order by always preferring the left side during merge.
	idx := make([]int, n)
	tmp := make([]int, n)
	for i := 0; i < n; i++ {
		idx[i] = i
	}

	stableSortIndices[T](idx, tmp, 0, n, less)

	out := make([]T, n)
	for i, original := range idx {
		out[i] = arr[original]
	}
	copy(arr, out)
}

func stableSortIndices[T any](idx, tmp []int, lo, hi int, less func(i, j int) bool) {
	if hi-lo <= 20 {
		for i := lo + 1; i < hi; i++ {
			v := idx[i]
			j := i - 1
			for j >= lo && less(v, idx[j]) {
				idx[j+1] = idx[j]
				j--
			}
			idx[j+1] = v
		}
		return
	}

	mid := lo + (hi-lo)/2
	stableSortIndices[T](idx, tmp, lo, mid, less)
	stableSortIndices[T](idx, tmp, mid, hi, less)

	// Already in order.
	if !less(idx[mid], idx[mid-1]) {
		return
	}

	i, j, k := lo, mid, lo
	for i < mid && j < hi {
		// Pick right only when strictly smaller; otherwise keep left first
		// to preserve stability.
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

func recursiveSlice[T any](arr []T, low, high, depth int, less func(i, j int) bool) {
	for high-low > 16 {
		if depth == 0 {
			heapsortInlineSlice(arr, low, high, less)
			return
		}
		depth--

		size := high - low + 1

		if size > 600 {
			p1, p2 := dualPivotPartitionSlice(arr, low, high, less)

			left := p1 - low
			mid := p2 - p1
			right := high - p2

			if left < mid && left < right {
				recursiveSlice(arr, low, p1-1, depth, less)
				recursiveSlice(arr, p1+1, p2-1, depth, less)
				low = p2 + 1
			} else if mid < right {
				recursiveSlice(arr, p1+1, p2-1, depth, less)
				recursiveSlice(arr, p2+1, high, depth, less)
				high = p1 - 1
			} else {
				recursiveSlice(arr, p2+1, high, depth, less)
				recursiveSlice(arr, low, p1-1, depth, less)
				low = p1 + 1
				high = p2 - 1
			}
		} else {
			pivot := partitionNintherSlice(arr, low, high, less)

			if pivot-low < high-pivot {
				recursiveSlice(arr, low, pivot-1, depth, less)
				low = pivot + 1
			} else {
				recursiveSlice(arr, pivot+1, high, depth, less)
				high = pivot - 1
			}
		}
	}

	if high > low {
		insertionSortSlice(arr, low, high, less)
	}
}

func partitionNintherSlice[T any](arr []T, low, high int, less func(i, j int) bool) int {
	size := high - low + 1
	mid := low + size/2

	if size > 90 {
		s := size / 8

		// Sort low triplet
		l1, l2, l3 := low, low+s, low+2*s
		if less(l2, l1) {
			arr[l1], arr[l2] = arr[l2], arr[l1]
		}
		if less(l3, l2) {
			arr[l2], arr[l3] = arr[l3], arr[l2]
			if less(l2, l1) {
				arr[l1], arr[l2] = arr[l2], arr[l1]
			}
		}

		// Sort mid triplet
		m1, m2, m3 := mid-s, mid, mid+s
		if less(m2, m1) {
			arr[m1], arr[m2] = arr[m2], arr[m1]
		}
		if less(m3, m2) {
			arr[m2], arr[m3] = arr[m3], arr[m2]
			if less(m2, m1) {
				arr[m1], arr[m2] = arr[m2], arr[m1]
			}
		}

		// Sort high triplet
		h1, h2, h3 := high-2*s, high-s, high
		if less(h2, h1) {
			arr[h1], arr[h2] = arr[h2], arr[h1]
		}
		if less(h3, h2) {
			arr[h2], arr[h3] = arr[h3], arr[h2]
			if less(h2, h1) {
				arr[h1], arr[h2] = arr[h2], arr[h1]
			}
		}

		// Get median of medians
		if less(l2, m2) {
			if less(m2, h2) {
				mid = m2
			} else if less(l2, h2) {
				mid = h2
			} else {
				mid = l2
			}
		} else {
			if less(l2, h2) {
				mid = l2
			} else if less(m2, h2) {
				mid = h2
			} else {
				mid = m2
			}
		}
	} else {
		// Median of three
		if less(mid, low) {
			arr[low], arr[mid] = arr[mid], arr[low]
		}
		if less(high, mid) {
			arr[mid], arr[high] = arr[high], arr[mid]
			if less(mid, low) {
				arr[low], arr[mid] = arr[mid], arr[low]
			}
		}
	}

	// Hoare partition
	arr[mid], arr[high] = arr[high], arr[mid]
	pivotIdx := high

	i := low - 1
	j := high

	for {
		for {
			i++
			if !less(i, pivotIdx) {
				break
			}
		}
		for {
			j--
			if j <= low || !less(pivotIdx, j) {
				break
			}
		}
		if i >= j {
			break
		}
		arr[i], arr[j] = arr[j], arr[i]
	}

	arr[i], arr[high] = arr[high], arr[i]
	return i
}

func dualPivotPartitionSlice[T any](arr []T, low, high int, less func(i, j int) bool) (int, int) {
	size := high - low + 1
	third := size / 3
	p1Idx := low + third
	p2Idx := high - third

	if less(p2Idx, p1Idx) {
		arr[p1Idx], arr[p2Idx] = arr[p2Idx], arr[p1Idx]
	}

	arr[p1Idx], arr[low] = arr[low], arr[p1Idx]
	arr[p2Idx], arr[high] = arr[high], arr[p2Idx]

	pivot1Idx := low
	pivot2Idx := high

	less1 := low + 1
	great := high - 1
	k := less1

	for k <= great {
		if less(k, pivot1Idx) {
			arr[k], arr[less1] = arr[less1], arr[k]
			less1++
			k++
		} else if less(pivot2Idx, k) {
			for less(pivot2Idx, great) && k < great {
				great--
			}
			arr[k], arr[great] = arr[great], arr[k]
			great--

			if less(k, pivot1Idx) {
				arr[k], arr[less1] = arr[less1], arr[k]
				less1++
			}
			k++
		} else {
			k++
		}
	}

	less1--
	great++
	arr[low], arr[less1] = arr[less1], arr[low]
	arr[high], arr[great] = arr[great], arr[high]

	return less1, great
}

func insertionSortSlice[T any](arr []T, low, high int, less func(i, j int) bool) {
	for i := low + 1; i <= high; i++ {
		val := arr[i]

		if !less(i, i-1) {
			continue
		}

		j := i - 1
		for j >= low && less(i, j) {
			j--
		}
		j++

		copy(arr[j+1:i+1], arr[j:i])
		arr[j] = val
	}
}

func shellSortAdaptiveSlice[T any](arr []T, less func(i, j int) bool) {
	n := len(arr)
	gaps := []int{701, 301, 132, 57, 23, 10, 4, 1}

	for _, gap := range gaps {
		if gap >= n {
			continue
		}

		for i := gap; i < n; i++ {
			temp := arr[i]
			j := i
			for j >= gap && less(i, j-gap) {
				arr[j] = arr[j-gap]
				j -= gap
			}
			arr[j] = temp
		}
	}
}

func heapsortInlineSlice[T any](arr []T, left, right int, less func(i, j int) bool) {
	n := right - left + 1

	for i := n/2 - 1; i >= 0; i-- {
		siftDownSlice(arr, left, i, n, less)
	}

	for i := n - 1; i > 0; i-- {
		arr[left], arr[left+i] = arr[left+i], arr[left]
		siftDownSlice(arr, left, 0, i, less)
	}
}

func siftDownSlice[T any](arr []T, offset, root, size int, less func(i, j int) bool) {
	for {
		child := 2*root + 1
		if child >= size {
			break
		}

		if child+1 < size && less(offset+child, offset+child+1) {
			child++
		}

		if !less(offset+root, offset+child) {
			break
		}

		arr[offset+root], arr[offset+child] = arr[offset+child], arr[offset+root]
		root = child
	}
}



// SortComparable - Generic sort for types implementing Comparable interface
func SortComparable[T Comparable[T]](arr []T) {
	n := len(arr)
	if n < 2 {
		return
	}

	// Ultra-fast path for tiny arrays
	if n <= 16 {
		insertionSortComparable(arr, 0, n-1)
		return
	}

	// Quick O(1) check: first vs last
	cmpFirst := arr[0].Compare(arr[n-1])
	if cmpFirst < 0 {
		// Cannot be reverse-sorted, check for ascending
		ascending := true
		for i := 1; i < n; i++ {
			if arr[i].Compare(arr[i-1]) < 0 {
				ascending = false
				break
			}
		}
		if ascending {
			return
		}
	} else if cmpFirst > 0 {
		// Could be reverse-sorted
		descending := true
		for i := 1; i < n; i++ {
			if arr[i].Compare(arr[i-1]) > 0 {
				descending = false
				break
			}
		}
		if descending {
			for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
				arr[i], arr[j] = arr[j], arr[i]
			}
			return
		}
	}

	// For medium arrays, check if nearly sorted
	if n < 2000 {
		inversions := 0
		maxInversions := n / 20
		for i := 1; i < n && inversions < maxInversions; i++ {
			if arr[i].Compare(arr[i-1]) < 0 {
				inversions++
			}
		}
		if inversions < maxInversions {
			shellSortAdaptiveComparable(arr)
			return
		}
	}

	maxDepth := bits(n) * 2
	recursiveComparable(arr, 0, n-1, maxDepth)
}

func recursiveComparable[T Comparable[T]](arr []T, low, high, depth int) {
	for high-low > 16 {
		if depth == 0 {
			heapsortInlineComparable(arr, low, high)
			return
		}
		depth--

		size := high - low + 1

		if size > 600 {
			p1, p2 := dualPivotPartitionComparable(arr, low, high)

			left := p1 - low
			mid := p2 - p1
			right := high - p2

			if left < mid && left < right {
				recursiveComparable(arr, low, p1-1, depth)
				recursiveComparable(arr, p1+1, p2-1, depth)
				low = p2 + 1
			} else if mid < right {
				recursiveComparable(arr, p1+1, p2-1, depth)
				recursiveComparable(arr, p2+1, high, depth)
				high = p1 - 1
			} else {
				recursiveComparable(arr, p2+1, high, depth)
				recursiveComparable(arr, low, p1-1, depth)
				low = p1 + 1
				high = p2 - 1
			}
		} else {
			pivot := partitionNintherComparable(arr, low, high)

			if pivot-low < high-pivot {
				recursiveComparable(arr, low, pivot-1, depth)
				low = pivot + 1
			} else {
				recursiveComparable(arr, pivot+1, high, depth)
				high = pivot - 1
			}
		}
	}

	if high > low {
		insertionSortComparable(arr, low, high)
	}
}

func partitionNintherComparable[T Comparable[T]](arr []T, low, high int) int {
	size := high - low + 1
	mid := low + size/2

	if size > 90 {
		s := size / 8

		// Sort low triplet
		l1, l2, l3 := low, low+s, low+2*s
		if arr[l2].Compare(arr[l1]) < 0 {
			arr[l1], arr[l2] = arr[l2], arr[l1]
		}
		if arr[l3].Compare(arr[l2]) < 0 {
			arr[l2], arr[l3] = arr[l3], arr[l2]
			if arr[l2].Compare(arr[l1]) < 0 {
				arr[l1], arr[l2] = arr[l2], arr[l1]
			}
		}

		// Sort mid triplet
		m1, m2, m3 := mid-s, mid, mid+s
		if arr[m2].Compare(arr[m1]) < 0 {
			arr[m1], arr[m2] = arr[m2], arr[m1]
		}
		if arr[m3].Compare(arr[m2]) < 0 {
			arr[m2], arr[m3] = arr[m3], arr[m2]
			if arr[m2].Compare(arr[m1]) < 0 {
				arr[m1], arr[m2] = arr[m2], arr[m1]
			}
		}

		// Sort high triplet
		h1, h2, h3 := high-2*s, high-s, high
		if arr[h2].Compare(arr[h1]) < 0 {
			arr[h1], arr[h2] = arr[h2], arr[h1]
		}
		if arr[h3].Compare(arr[h2]) < 0 {
			arr[h2], arr[h3] = arr[h3], arr[h2]
			if arr[h2].Compare(arr[h1]) < 0 {
				arr[h1], arr[h2] = arr[h2], arr[h1]
			}
		}

		// Get median of medians
		if arr[l2].Compare(arr[m2]) < 0 {
			if arr[m2].Compare(arr[h2]) < 0 {
				mid = m2
			} else if arr[l2].Compare(arr[h2]) < 0 {
				mid = h2
			} else {
				mid = l2
			}
		} else {
			if arr[l2].Compare(arr[h2]) < 0 {
				mid = l2
			} else if arr[m2].Compare(arr[h2]) < 0 {
				mid = h2
			} else {
				mid = m2
			}
		}
	} else {
		// Median of three
		if arr[mid].Compare(arr[low]) < 0 {
			arr[low], arr[mid] = arr[mid], arr[low]
		}
		if arr[high].Compare(arr[mid]) < 0 {
			arr[mid], arr[high] = arr[high], arr[mid]
			if arr[mid].Compare(arr[low]) < 0 {
				arr[low], arr[mid] = arr[mid], arr[low]
			}
		}
	}

	pivot := arr[mid]
	arr[mid], arr[high] = arr[high], arr[mid]

	i := low - 1
	j := high

	for {
		for {
			i++
			if arr[i].Compare(pivot) >= 0 {
				break
			}
		}
		for {
			j--
			if j <= low || arr[j].Compare(pivot) <= 0 {
				break
			}
		}
		if i >= j {
			break
		}
		arr[i], arr[j] = arr[j], arr[i]
	}

	arr[i], arr[high] = arr[high], arr[i]
	return i
}

func dualPivotPartitionComparable[T Comparable[T]](arr []T, low, high int) (int, int) {
	size := high - low + 1
	third := size / 3
	p1Idx := low + third
	p2Idx := high - third

	if arr[p2Idx].Compare(arr[p1Idx]) < 0 {
		arr[p1Idx], arr[p2Idx] = arr[p2Idx], arr[p1Idx]
	}

	pivot1 := arr[p1Idx]
	pivot2 := arr[p2Idx]

	arr[p1Idx], arr[low] = arr[low], arr[p1Idx]
	arr[p2Idx], arr[high] = arr[high], arr[p2Idx]

	less := low + 1
	great := high - 1
	k := less

	for k <= great {
		if arr[k].Compare(pivot1) < 0 {
			arr[k], arr[less] = arr[less], arr[k]
			less++
			k++
		} else if arr[k].Compare(pivot2) > 0 {
			for arr[great].Compare(pivot2) > 0 && k < great {
				great--
			}
			arr[k], arr[great] = arr[great], arr[k]
			great--

			if arr[k].Compare(pivot1) < 0 {
				arr[k], arr[less] = arr[less], arr[k]
				less++
			}
			k++
		} else {
			k++
		}
	}

	less--
	great++
	arr[low], arr[less] = arr[less], pivot1
	arr[high], arr[great] = arr[great], pivot2

	return less, great
}

func insertionSortComparable[T Comparable[T]](arr []T, low, high int) {
	for i := low + 1; i <= high; i++ {
		val := arr[i]

		if val.Compare(arr[i-1]) >= 0 {
			continue
		}

		if val.Compare(arr[low]) <= 0 {
			copy(arr[low+1:i+1], arr[low:i])
			arr[low] = val
			continue
		}

		left, right := low, i
		for left < right {
			mid := (left + right) >> 1
			if val.Compare(arr[mid]) < 0 {
				right = mid
			} else {
				left = mid + 1
			}
		}

		copy(arr[left+1:i+1], arr[left:i])
		arr[left] = val
	}
}

func shellSortAdaptiveComparable[T Comparable[T]](arr []T) {
	n := len(arr)
	gaps := []int{701, 301, 132, 57, 23, 10, 4, 1}

	for _, gap := range gaps {
		if gap >= n {
			continue
		}

		for i := gap; i < n; i++ {
			temp := arr[i]
			j := i
			for j >= gap && temp.Compare(arr[j-gap]) < 0 {
				arr[j] = arr[j-gap]
				j -= gap
			}
			arr[j] = temp
		}
	}
}

func heapsortInlineComparable[T Comparable[T]](arr []T, left, right int) {
	n := right - left + 1

	for i := n/2 - 1; i >= 0; i-- {
		siftDownComparable(arr, left, i, n)
	}

	for i := n - 1; i > 0; i-- {
		arr[left], arr[left+i] = arr[left+i], arr[left]
		siftDownComparable(arr, left, 0, i)
	}
}

func siftDownComparable[T Comparable[T]](arr []T, offset, root, size int) {
	for {
		child := 2*root + 1
		if child >= size {
			break
		}

		if child+1 < size && arr[offset+child].Compare(arr[offset+child+1]) < 0 {
			child++
		}

		if arr[offset+root].Compare(arr[offset+child]) >= 0 {
			break
		}

		arr[offset+root], arr[offset+child] = arr[offset+child], arr[offset+root]
		root = child
	}
}


func IsSortedComparable[T Comparable[T]](arr []T) bool {
	for i := 1; i < len(arr); i++ {
		if arr[i].Compare(arr[i-1]) < 0 {
			return false
		}
	}
	return true
}

// Search uses binary search to find and return the smallest index i in [0, n)
// at which f(i) is true, assuming f(i) == true implies f(i+1) == true.
// If there is no such index, Search returns n.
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

// SearchInts searches for x in a sorted slice of ints and returns the insertion index.
func SearchInts(a []int, x int) int {
	i, j := 0, len(a)
	for i < j {
		h := int(uint(i+j) >> 1)
		if a[h] < x {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}

// SearchFloat64s searches for x in a sorted slice of float64 and returns the insertion index.
func SearchFloat64s(a []float64, x float64) int {
	i, j := 0, len(a)
	for i < j {
		h := int(uint(i+j) >> 1)
		if a[h] < x {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}

// SearchStrings searches for x in a sorted slice of strings and returns the insertion index.
func SearchStrings(a []string, x string) int {
	i, j := 0, len(a)
	for i < j {
		h := int(uint(i+j) >> 1)
		if a[h] < x {
			i = h + 1
		} else {
			j = h
		}
	}
	return i
}

// Strings sorts a slice of strings in increasing order.
func Strings(x []string) {
	Sort(x)
}

// StringsAreSorted reports whether x is sorted in increasing order.
func StringsAreSorted(x []string) bool {
	for i := 1; i < len(x); i++ {
		if x[i] < x[i-1] {
			return false
		}
	}
	return true
}
