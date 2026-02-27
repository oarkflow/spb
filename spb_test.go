package spb

import (
	"fmt"
	"sort"
	"testing"
	"time"
)

func TestSortSlice_CustomStruct(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}

	people := []Person{
		{"Alice", 30},
		{"Bob", 25},
		{"Charlie", 35},
		{"Diana", 28},
	}

	// Sort by age
	SortSlice(people, func(i, j int) bool {
		return people[i].Age < people[j].Age
	})

	if people[0].Age != 25 || people[3].Age != 35 {
		t.Errorf("Sort by age failed")
	}

	// Sort by name
	SortSlice(people, func(i, j int) bool {
		return people[i].Name < people[j].Name
	})

	if people[0].Name != "Alice" || people[3].Name != "Diana" {
		t.Errorf("Sort by name failed")
	}
}

func TestSortSlice_NestedStruct(t *testing.T) {
	type Address struct {
		City string
		Zip  int
	}
	type Employee struct {
		Name    string
		Salary  float64
		Address Address
	}

	employees := []Employee{
		{"John", 75000, Address{"NYC", 10001}},
		{"Jane", 85000, Address{"LA", 90001}},
		{"Bob", 65000, Address{"Chicago", 60601}},
		{"Alice", 95000, Address{"Boston", 02101}},
	}

	// Sort by salary
	Slice(employees, func(i, j int) bool {
		return employees[i].Salary < employees[j].Salary
	})

	if employees[0].Salary != 65000 || employees[3].Salary != 95000 {
		t.Errorf("Sort by salary failed")
	}

	// Sort by city
	Slice(employees, func(i, j int) bool {
		return employees[i].Address.City < employees[j].Address.City
	})

	if employees[0].Address.City != "Boston" {
		t.Errorf("Sort by city failed")
	}
}

func TestSortSlice_MultipleFields(t *testing.T) {
	type Record struct {
		Priority int
		Name     string
	}

	records := []Record{
		{2, "Task B"},
		{1, "Task C"},
		{2, "Task A"},
		{1, "Task D"},
		{3, "Task E"},
	}

	// Sort by priority first, then by name
	SortSlice(records, func(i, j int) bool {
		if records[i].Priority != records[j].Priority {
			return records[i].Priority < records[j].Priority
		}
		return records[i].Name < records[j].Name
	})

	if records[0].Priority != 1 || records[0].Name != "Task C" {
		t.Errorf("Multi-field sort failed")
	}
	if records[2].Priority != 2 || records[2].Name != "Task A" {
		t.Errorf("Multi-field sort failed")
	}
}

func TestSortSlice_TimeStruct(t *testing.T) {
	type Event struct {
		Name string
		Time time.Time
	}

	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	events := []Event{
		{"Event C", base.Add(72 * time.Hour)},
		{"Event A", base.Add(24 * time.Hour)},
		{"Event D", base.Add(96 * time.Hour)},
		{"Event B", base.Add(48 * time.Hour)},
	}

	SortSlice(events, func(i, j int) bool {
		return events[i].Time.Before(events[j].Time)
	})

	if events[0].Name != "Event A" || events[3].Name != "Event D" {
		t.Errorf("Time-based sort failed")
	}
}

func TestSliceStable_PreservesOrderForEqualKeys(t *testing.T) {
	type Item struct {
		Group string
		ID    int
	}

	items := []Item{
		{Group: "b", ID: 1},
		{Group: "a", ID: 2},
		{Group: "b", ID: 3},
		{Group: "a", ID: 4},
		{Group: "b", ID: 5},
	}

	SliceStable(items, func(i, j int) bool {
		return items[i].Group < items[j].Group
	})

	if items[0].ID != 2 || items[1].ID != 4 {
		t.Fatalf("stable ordering for group 'a' not preserved: got IDs %d, %d", items[0].ID, items[1].ID)
	}
	if items[2].ID != 1 || items[3].ID != 3 || items[4].ID != 5 {
		t.Fatalf("stable ordering for group 'b' not preserved: got IDs %d, %d, %d", items[2].ID, items[3].ID, items[4].ID)
	}
}

func TestSortSliceStable_Alias(t *testing.T) {
	type Item struct {
		Key int
		ID  int
	}
	items := []Item{
		{Key: 2, ID: 10},
		{Key: 1, ID: 11},
		{Key: 2, ID: 12},
		{Key: 1, ID: 13},
	}

	SortSliceStable(items, func(i, j int) bool {
		return items[i].Key < items[j].Key
	})

	if items[0].ID != 11 || items[1].ID != 13 || items[2].ID != 10 || items[3].ID != 12 {
		t.Fatalf("SortSliceStable did not preserve stable order: %+v", items)
	}
}

func BenchmarkSortSlice_Struct(b *testing.B) {
	type Person struct {
		Name string
		Age  int
	}

	people := make([]Person, 1000)
	for i := range people {
		people[i] = Person{Name: "Person", Age: 1000 - i}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]Person, len(people))
		copy(data, people)
		SortSlice(data, func(i, j int) bool {
			return data[i].Age < data[j].Age
		})
	}
}

func BenchmarkGoStdSortSlice_Struct(b *testing.B) {
	type Person struct {
		Name string
		Age  int
	}

	people := make([]Person, 1000)
	for i := range people {
		people[i] = Person{Name: "Person", Age: 1000 - i}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]Person, len(people))
		copy(data, people)
		sort.Slice(data, func(i, j int) bool {
			return data[i].Age < data[j].Age
		})
	}
}

func BenchmarkSortSlice_NestedStruct(b *testing.B) {
	type Address struct {
		City string
		Zip  int
	}
	type Employee struct {
		Name    string
		Salary  float64
		Address Address
	}

	employees := make([]Employee, 1000)
	for i := range employees {
		employees[i] = Employee{
			Name:    fmt.Sprintf("Employee%d", i),
			Salary:  float64(100000 - i*10),
			Address: Address{City: fmt.Sprintf("City%d", i%100), Zip: 10000 + i},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]Employee, len(employees))
		copy(data, employees)
		SortSlice(data, func(i, j int) bool {
			return data[i].Salary < data[j].Salary
		})
	}
}

func BenchmarkGoStdSortSlice_NestedStruct(b *testing.B) {
	type Address struct {
		City string
		Zip  int
	}
	type Employee struct {
		Name    string
		Salary  float64
		Address Address
	}

	employees := make([]Employee, 1000)
	for i := range employees {
		employees[i] = Employee{
			Name:    fmt.Sprintf("Employee%d", i),
			Salary:  float64(100000 - i*10),
			Address: Address{City: fmt.Sprintf("City%d", i%100), Zip: 10000 + i},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]Employee, len(employees))
		copy(data, employees)
		sort.Slice(data, func(i, j int) bool {
			return data[i].Salary < data[j].Salary
		})
	}
}

func TestStrings(t *testing.T) {
	data := []string{"zebra", "apple", "mango", "banana", "cherry"}
	Strings(data)

	if !StringsAreSorted(data) {
		t.Fatalf("expected sorted strings, got: %v", data)
	}
}

func TestStringsAreSorted(t *testing.T) {
	if !StringsAreSorted([]string{"a", "b", "c"}) {
		t.Fatalf("expected sorted slice to be true")
	}
	if StringsAreSorted([]string{"b", "a", "c"}) {
		t.Fatalf("expected unsorted slice to be false")
	}
}

func TestSearch(t *testing.T) {
	idx := Search(10, func(i int) bool { return i >= 7 })
	if idx != 7 {
		t.Fatalf("expected index 7, got %d", idx)
	}

	idx = Search(10, func(i int) bool { return false })
	if idx != 10 {
		t.Fatalf("expected index 10 when predicate always false, got %d", idx)
	}
}

func TestSearchInts(t *testing.T) {
	data := []int{1, 3, 5, 7, 9}
	if got := SearchInts(data, 5); got != 2 {
		t.Fatalf("expected 2, got %d", got)
	}
	if got := SearchInts(data, 6); got != 3 {
		t.Fatalf("expected insertion index 3, got %d", got)
	}
	if got := SearchInts(data, 10); got != 5 {
		t.Fatalf("expected insertion index 5, got %d", got)
	}
}

func TestSearchFloat64s(t *testing.T) {
	data := []float64{1.1, 2.2, 4.4, 8.8}
	if got := SearchFloat64s(data, 4.4); got != 2 {
		t.Fatalf("expected 2, got %d", got)
	}
	if got := SearchFloat64s(data, 3.3); got != 2 {
		t.Fatalf("expected insertion index 2, got %d", got)
	}
}

func TestSearchStrings(t *testing.T) {
	data := []string{"ant", "cat", "dog", "zebra"}
	if got := SearchStrings(data, "cat"); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
	if got := SearchStrings(data, "cow"); got != 2 {
		t.Fatalf("expected insertion index 2, got %d", got)
	}
}
