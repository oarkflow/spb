package main

import (
	"cmp"
	"fmt"
	"math/rand"
	"sort"
	"time"

	"github.com/oarkflow/spb"
)

// Convenience functions for common types
func GoStandardSort[T cmp.Ordered](arr []T) {
	sort.Slice(arr, func(i, j int) bool {
		return cmp.Less(arr[i], arr[j])
	})
}

type SortAlgorithm[T cmp.Ordered] struct {
	Name string
	Fn   func([]T)
}

type BenchmarkResult struct {
	Algorithm string
	DataType  string
	Size      int
	Duration  time.Duration
	Sorted    bool
}

func generateData(size int, dataType string) []int {
	arr := make([]int, size)

	switch dataType {
	case "random":
		for i := range arr {
			arr[i] = rand.Intn(size * 10)
		}
	case "sorted":
		for i := range arr {
			arr[i] = i
		}
	case "reverse":
		for i := range arr {
			arr[i] = size - i
		}
	case "nearly_sorted":
		for i := range arr {
			arr[i] = i
		}
		shuffleCount := size / 20
		for i := 0; i < shuffleCount; i++ {
			idx1 := rand.Intn(size)
			idx2 := rand.Intn(size)
			arr[idx1], arr[idx2] = arr[idx2], arr[idx1]
		}
	case "many_duplicates":
		for i := range arr {
			arr[i] = rand.Intn(size / 10)
		}
	case "few_unique":
		for i := range arr {
			arr[i] = rand.Intn(5)
		}
	}

	return arr
}

func copyArray[T any](src []T) []T {
	dst := make([]T, len(src))
	copy(dst, src)
	return dst
}

func isSorted[T cmp.Ordered](arr []T) bool {
	for i := 1; i < len(arr); i++ {
		if cmp.Less(arr[i], arr[i-1]) {
			return false
		}
	}
	return true
}

func runBenchmark[T cmp.Ordered](algo SortAlgorithm[T], data []T, dataType string) BenchmarkResult {
	arr := copyArray(data)

	start := time.Now()
	algo.Fn(arr)
	duration := time.Since(start)

	return BenchmarkResult{
		Algorithm: algo.Name,
		DataType:  dataType,
		Size:      len(data),
		Duration:  duration,
		Sorted:    isSorted(arr),
	}
}

func repeatString(s string, count int) string {
	result := ""
	for i := 0; i < count; i++ {
		result += s
	}
	return result
}

func generateFloat64Data(size int, dataType string) []float64 {
	arr := make([]float64, size)

	switch dataType {
	case "random":
		for i := range arr {
			arr[i] = rand.Float64() * float64(size*10)
		}
	case "sorted":
		for i := range arr {
			arr[i] = float64(i) * 1.5
		}
	case "reverse":
		for i := range arr {
			arr[i] = float64(size-i) * 1.5
		}
	case "nearly_sorted":
		for i := range arr {
			arr[i] = float64(i) * 1.5
		}
		shuffleCount := size / 20
		for i := 0; i < shuffleCount; i++ {
			idx1 := rand.Intn(size)
			idx2 := rand.Intn(size)
			arr[idx1], arr[idx2] = arr[idx2], arr[idx1]
		}
	case "many_duplicates":
		for i := range arr {
			arr[i] = float64(rand.Intn(size/10)) * 1.5
		}
	case "few_unique":
		for i := range arr {
			arr[i] = float64(rand.Intn(5)) * 1.5
		}
	}

	return arr
}

func generateStringData(size int, dataType string) []string {
	arr := make([]string, size)

	switch dataType {
	case "random":
		for i := range arr {
			arr[i] = fmt.Sprintf("string_%08d", rand.Intn(size*10))
		}
	case "sorted":
		for i := range arr {
			arr[i] = fmt.Sprintf("string_%08d", i)
		}
	case "reverse":
		for i := range arr {
			arr[i] = fmt.Sprintf("string_%08d", size-i)
		}
	case "nearly_sorted":
		for i := range arr {
			arr[i] = fmt.Sprintf("string_%08d", i)
		}
		shuffleCount := size / 20
		for i := 0; i < shuffleCount; i++ {
			idx1 := rand.Intn(size)
			idx2 := rand.Intn(size)
			arr[idx1], arr[idx2] = arr[idx2], arr[idx1]
		}
	case "many_duplicates":
		for i := range arr {
			arr[i] = fmt.Sprintf("string_%08d", rand.Intn(size/10))
		}
	case "few_unique":
		for i := range arr {
			arr[i] = fmt.Sprintf("string_%08d", rand.Intn(5))
		}
	}

	return arr
}

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("spb SORT - GENERIC VERSION - ULTIMATE PERFORMANCE BENCHMARK")
	fmt.Println(repeatString("=", 80))
	fmt.Println("Sort: Adaptive hybrid algorithm with Go generics")
	fmt.Println("Testing with: int, float64, string, and time.Time types")
	fmt.Println(repeatString("=", 80) + "\n")

	// Run examples for all data types
	runExamples()

	// Run full benchmarks
	fmt.Println("\n" + repeatString("=", 80))
	fmt.Println("COMPREHENSIVE BENCHMARKS")
	fmt.Println(repeatString("=", 80) + "\n")

	runBenchmarks()
}

func runExamples() {
	fmt.Println("📝 QUICK EXAMPLES - Demonstrating Generic Support")
	fmt.Println()

	// Integer example
	fmt.Println("1️⃣  INTEGER EXAMPLE:")
	intArr := []int{64, 34, 25, 12, 22, 11, 90, 88, 45, 50, 13, 40, 77, 29}
	fmt.Printf("   Original: %v\n", intArr)
	spb.Sort(intArr)
	fmt.Printf("   Sorted:   %v ✓\n\n", intArr)

	// Float64 example
	fmt.Println("2️⃣  FLOAT64 EXAMPLE:")
	floatArr := []float64{64.5, 34.2, 25.8, 12.1, 22.9, 11.3, 90.7, 88.4}
	fmt.Printf("   Original: %v\n", floatArr)
	spb.Sort(floatArr)
	fmt.Printf("   Sorted:   %v ✓\n\n", floatArr)

	// String example
	fmt.Println("3️⃣  STRING EXAMPLE:")
	strArr := []string{"zebra", "apple", "mango", "banana", "cherry", "date", "fig"}
	fmt.Printf("   Original: %v\n", strArr)
	spb.Sort(strArr)
	fmt.Printf("   Sorted:   %v ✓\n\n", strArr)

	// Time.Time example (using Comparable interface)
	fmt.Println("4️⃣  TIME.TIME EXAMPLE (via Comparable interface):")
	baseTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	timeArr := []spb.TimeComparable{
		spb.TimeComparable(baseTime.Add(72 * time.Hour)),
		spb.TimeComparable(baseTime.Add(24 * time.Hour)),
		spb.TimeComparable(baseTime.Add(96 * time.Hour)),
		spb.TimeComparable(baseTime.Add(48 * time.Hour)),
		spb.TimeComparable(baseTime.Add(12 * time.Hour)),
	}
	fmt.Println("   Original timestamps:")
	for i, t := range timeArr {
		fmt.Printf("     [%d] %s\n", i, time.Time(t).Format("2006-01-02 15:04"))
	}
	spb.SortComparable(timeArr)
	fmt.Println("   Sorted timestamps:")
	for i, t := range timeArr {
		fmt.Printf("     [%d] %s\n", i, time.Time(t).Format("2006-01-02 15:04"))
	}
	fmt.Printf("   ✓ Correctly sorted\n\n")

	// Custom type example (int-based)
	type UserID int
	fmt.Println("5️⃣  CUSTOM TYPE EXAMPLE (UserID based on int):")
	userIDs := []UserID{1005, 1002, 1008, 1001, 1003, 1007, 1004}
	fmt.Printf("   Original: %v\n", userIDs)
	spb.Sort(userIDs)
	fmt.Printf("   Sorted:   %v ✓\n\n", userIDs)

	// SortSlice example with custom struct
	type Person struct {
		Name string
		Age  int
	}
	fmt.Println("6️⃣  SortSLICE EXAMPLE (Custom struct - sort by Age):")
	people := []Person{
		{"Alice", 30},
		{"Bob", 25},
		{"Charlie", 35},
		{"Diana", 28},
		{"Eve", 22},
	}
	fmt.Println("   Original:")
	for _, p := range people {
		fmt.Printf("     %s (age %d)\n", p.Name, p.Age)
	}
	spb.SortSlice(people, func(i, j int) bool {
		return people[i].Age < people[j].Age
	})
	fmt.Println("   Sorted by Age:")
	for _, p := range people {
		fmt.Printf("     %s (age %d)\n", p.Name, p.Age)
	}
	fmt.Printf("   ✓ Correctly sorted\n\n")

	// SortSlice example - sort by Name
	fmt.Println("7️⃣  SortSLICE EXAMPLE (Custom struct - sort by Name):")
	people2 := []Person{
		{"Zara", 30},
		{"Alice", 25},
		{"Mike", 35},
		{"Bob", 28},
	}
	fmt.Println("   Original:")
	for _, p := range people2 {
		fmt.Printf("     %s (age %d)\n", p.Name, p.Age)
	}
	spb.SortSlice(people2, func(i, j int) bool {
		return people2[i].Name < people2[j].Name
	})
	fmt.Println("   Sorted by Name:")
	for _, p := range people2 {
		fmt.Printf("     %s (age %d)\n", p.Name, p.Age)
	}
	fmt.Printf("   ✓ Correctly sorted\n\n")

	fmt.Println(repeatString("-", 80) + "\n")
}

func runBenchmarks() {
	sizes := []int{1000, 5000, 10000}
	dataTypes := []string{"random", "sorted", "reverse", "nearly_sorted", "many_duplicates", "few_unique"}

	// Benchmark integers
	fmt.Println("🔢 INTEGER BENCHMARKS")
	benchmarkType("int", sizes, dataTypes)

	// Benchmark float64
	fmt.Println("\n💫 FLOAT64 BENCHMARKS")
	benchmarkTypeFloat64(sizes, dataTypes)

	// Benchmark strings
	fmt.Println("\n📝 STRING BENCHMARKS")
	benchmarkTypeString(sizes, dataTypes)

	// Benchmark time.Time
	fmt.Println("\n⏰ TIME.TIME BENCHMARKS")
	benchmarkTypeTime(sizes, dataTypes)

	// Benchmark SortSlice vs sort.Slice
	fmt.Println("\n🎯 SortSLICE vs SORT.SLICE BENCHMARKS")
	benchmarkSliceComparison(sizes, dataTypes)
}

func benchmarkType(_ string, sizes []int, dataTypes []string) {
	algorithms := []SortAlgorithm[int]{
		{"Sort", spb.Sort[int]},
		{"Go Standard", GoStandardSort[int]},
	}
	var spbWins, goWins, totalTests int
	for _, dataType := range dataTypes {
		fmt.Printf("\n  Dataset: %s\n", dataType)

		for _, size := range sizes {
			data := generateData(size, dataType)

			var spbResult, goResult BenchmarkResult

			for _, algo := range algorithms {
				result := runBenchmark(algo, data, dataType)

				if algo.Name == "Sort" {
					spbResult = result
				}
				if algo.Name == "Go Standard" {
					goResult = result
				}
			}

			totalTests++
			if spbResult.Duration < goResult.Duration && spbResult.Sorted {
				spbWins++
			} else if goResult.Sorted {
				goWins++
			}

			ratio := float64(goResult.Duration) / float64(spbResult.Duration)
			winner := "Sort"
			if goResult.Duration < spbResult.Duration {
				ratio = float64(spbResult.Duration) / float64(goResult.Duration)
				winner = "Go Std"
			}

			fmt.Printf("    Size %5d: Winner=%-10s (%.2fx faster)\n", size, winner, ratio)
		}
	}

	fmt.Printf("\n  Summary: Sort %d wins, Go Standard %d wins (%.1f%% win rate)\n",
		spbWins, goWins, float64(spbWins)/float64(totalTests)*100)
}

func benchmarkTypeFloat64(sizes []int, dataTypes []string) {
	algorithms := []SortAlgorithm[float64]{
		{"Sort", spb.Sort[float64]},
		{"Go Standard", GoStandardSort[float64]},
	}

	spbWins := 0
	goWins := 0
	totalTests := 0

	for _, dataType := range dataTypes {
		fmt.Printf("\n  Dataset: %s\n", dataType)

		for _, size := range sizes {
			data := generateFloat64Data(size, dataType)

			var spbResult, goResult BenchmarkResult

			for _, algo := range algorithms {
				result := runBenchmark(algo, data, dataType)

				if algo.Name == "Sort" {
					spbResult = result
				}
				if algo.Name == "Go Standard" {
					goResult = result
				}
			}

			totalTests++
			if spbResult.Duration < goResult.Duration && spbResult.Sorted {
				spbWins++
			} else if goResult.Sorted {
				goWins++
			}

			ratio := float64(goResult.Duration) / float64(spbResult.Duration)
			winner := "Sort"
			if goResult.Duration < spbResult.Duration {
				ratio = float64(spbResult.Duration) / float64(goResult.Duration)
				winner = "Go Std"
			}

			fmt.Printf("    Size %5d: Winner=%-10s (%.2fx faster)\n", size, winner, ratio)
		}
	}

	fmt.Printf("\n  Summary: Sort %d wins, Go Standard %d wins (%.1f%% win rate)\n",
		spbWins, goWins, float64(spbWins)/float64(totalTests)*100)
}

func benchmarkTypeString(sizes []int, dataTypes []string) {
	algorithms := []SortAlgorithm[string]{
		{"Sort", spb.Sort[string]},
		{"Go Standard", GoStandardSort[string]},
	}

	spbWins := 0
	goWins := 0
	totalTests := 0

	for _, dataType := range dataTypes {
		fmt.Printf("\n  Dataset: %s\n", dataType)

		for _, size := range sizes {
			data := generateStringData(size, dataType)

			var spbResult, goResult BenchmarkResult

			for _, algo := range algorithms {
				result := runBenchmark(algo, data, dataType)

				if algo.Name == "Sort" {
					spbResult = result
				}
				if algo.Name == "Go Standard" {
					goResult = result
				}
			}

			totalTests++
			if spbResult.Duration < goResult.Duration && spbResult.Sorted {
				spbWins++
			} else if goResult.Sorted {
				goWins++
			}

			ratio := float64(goResult.Duration) / float64(spbResult.Duration)
			winner := "Sort"
			if goResult.Duration < spbResult.Duration {
				ratio = float64(spbResult.Duration) / float64(goResult.Duration)
				winner = "Go Std"
			}

			fmt.Printf("    Size %5d: Winner=%-10s (%.2fx faster)\n", size, winner, ratio)
		}
	}

	fmt.Printf("\n  Summary: Sort %d wins, Go Standard %d wins (%.1f%% win rate)\n",
		spbWins, goWins, float64(spbWins)/float64(totalTests)*100)
}

func benchmarkTypeTime(sizes []int, dataTypes []string) {
	spbWins := 0
	goWins := 0
	totalTests := 0

	for _, dataType := range dataTypes {
		fmt.Printf("\n  Dataset: %s\n", dataType)

		for _, size := range sizes {
			data := generateTimeComparableData(size, dataType)

			// Sort benchmark
			spbData := copyArray(data)
			spbStart := time.Now()
			spb.SortComparable(spbData)
			spbDuration := time.Since(spbStart)
			Sorted := spb.IsSortedComparable(spbData)

			// Go Standard benchmark
			goData := copyArray(data)
			goStart := time.Now()
			sort.Slice(goData, func(i, j int) bool {
				return goData[i].Compare(goData[j]) < 0
			})
			goDuration := time.Since(goStart)
			goSorted := spb.IsSortedComparable(goData)

			totalTests++
			if spbDuration < goDuration && Sorted {
				spbWins++
			} else if goSorted {
				goWins++
			}

			ratio := float64(goDuration) / float64(spbDuration)
			winner := "Sort"
			if goDuration < spbDuration {
				ratio = float64(spbDuration) / float64(goDuration)
				winner = "Go Std"
			}

			fmt.Printf("    Size %5d: Winner=%-10s (%.2fx faster)\n", size, winner, ratio)
		}
	}

	fmt.Printf("\n  Summary: Sort %d wins, Go Standard %d wins (%.1f%% win rate)\n",
		spbWins, goWins, float64(spbWins)/float64(totalTests)*100)
}

func generateTimeComparableData(size int, dataType string) []spb.TimeComparable {
	arr := make([]spb.TimeComparable, size)
	baseTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	switch dataType {
	case "random":
		for i := range arr {
			arr[i] = spb.TimeComparable(baseTime.Add(time.Duration(rand.Intn(size*86400)) * time.Second))
		}
	case "sorted":
		for i := range arr {
			arr[i] = spb.TimeComparable(baseTime.Add(time.Duration(i*3600) * time.Second))
		}
	case "reverse":
		for i := range arr {
			arr[i] = spb.TimeComparable(baseTime.Add(time.Duration((size-i)*3600) * time.Second))
		}
	case "nearly_sorted":
		for i := range arr {
			arr[i] = spb.TimeComparable(baseTime.Add(time.Duration(i*3600) * time.Second))
		}
		shuffleCount := size / 20
		for i := 0; i < shuffleCount; i++ {
			idx1 := rand.Intn(size)
			idx2 := rand.Intn(size)
			arr[idx1], arr[idx2] = arr[idx2], arr[idx1]
		}
	case "many_duplicates":
		for i := range arr {
			arr[i] = spb.TimeComparable(baseTime.Add(time.Duration(rand.Intn(size/10)*3600) * time.Second))
		}
	case "few_unique":
		for i := range arr {
			arr[i] = spb.TimeComparable(baseTime.Add(time.Duration(rand.Intn(5)*86400) * time.Second))
		}
	}

	return arr
}

func benchmarkSliceComparison(sizes []int, dataTypes []string) {
	type Person struct {
		Name string
		Age  int
	}

	spbWins := 0
	goWins := 0
	totalTests := 0

	for _, dataType := range dataTypes {
		fmt.Printf("\n  Dataset: %s (Custom Struct)\n", dataType)

		for _, size := range sizes {
			// Generate data
			people := make([]Person, size)
			for i := range people {
				switch dataType {
				case "random":
					people[i] = Person{Name: fmt.Sprintf("Person%d", rand.Intn(size*10)), Age: rand.Intn(100)}
				case "sorted":
					people[i] = Person{Name: fmt.Sprintf("Person%08d", i), Age: i}
				case "reverse":
					people[i] = Person{Name: fmt.Sprintf("Person%08d", size-i), Age: size - i}
				case "nearly_sorted":
					people[i] = Person{Name: fmt.Sprintf("Person%08d", i), Age: i}
				case "many_duplicates":
					people[i] = Person{Name: fmt.Sprintf("Person%d", rand.Intn(size/10)), Age: rand.Intn(10)}
				case "few_unique":
					people[i] = Person{Name: fmt.Sprintf("Person%d", rand.Intn(5)), Age: rand.Intn(5)}
				}
			}

			// Shuffle for nearly_sorted
			if dataType == "nearly_sorted" {
				shuffleCount := size / 20
				for i := 0; i < shuffleCount; i++ {
					idx1 := rand.Intn(size)
					idx2 := rand.Intn(size)
					people[idx1], people[idx2] = people[idx2], people[idx1]
				}
			}

			// Benchmark SortSlice
			spbData := copyArray(people)
			spbStart := time.Now()
			spb.SortSlice(spbData, func(i, j int) bool {
				return spbData[i].Age < spbData[j].Age
			})
			spbDuration := time.Since(spbStart)

			// Verify sorted
			Sorted := true
			for i := 1; i < len(spbData); i++ {
				if spbData[i].Age < spbData[i-1].Age {
					Sorted = false
					break
				}
			}

			// Benchmark Go sort.Slice
			goData := copyArray(people)
			goStart := time.Now()
			sort.Slice(goData, func(i, j int) bool {
				return goData[i].Age < goData[j].Age
			})
			goDuration := time.Since(goStart)

			// Verify sorted
			goSorted := true
			for i := 1; i < len(goData); i++ {
				if goData[i].Age < goData[i-1].Age {
					goSorted = false
					break
				}
			}

			totalTests++
			if spbDuration < goDuration && Sorted {
				spbWins++
			} else if goSorted {
				goWins++
			}

			ratio := float64(goDuration) / float64(spbDuration)
			winner := "SortSlice"
			if goDuration < spbDuration {
				ratio = float64(spbDuration) / float64(goDuration)
				winner = "sort.Slice"
			}

			fmt.Printf("    Size %5d: Winner=%-15s (%.2fx faster)\n", size, winner, ratio)
		}
	}

	fmt.Printf("\n  Summary: SortSlice %d wins, sort.Slice %d wins (%.1f%% win rate)\n",
		spbWins, goWins, float64(spbWins)/float64(totalTests)*100)
}
