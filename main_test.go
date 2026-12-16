package main

import (
	"testing"
)

func testData() []Expense {
	return []Expense{
		{Amount: 50, Category: "food"},
		{Amount: 30.5, Category: "food"},
		{Amount: 120, Category: "transport"},
	}
}
func TestTotal(t *testing.T) {
	list := testData()
	got := total(list)
	want := 200.5

	if got != want {
		t.Errorf("total()  %v, want %v", got, want)
	}
}

func TestTotalEmpty(t *testing.T) {
	list := []Expense{}
	isEmpty := total(list)
	if isEmpty != 0 {
		t.Errorf("total() %v, want %v", isEmpty, 0)
		return
	}
}

func TestTotalByCategory(t *testing.T) {
	list := testData()
	got := totalByCategory(list, "food")
	want := 80.5
	if got != want {
		t.Errorf("totalByCategory(food) = %v, want %v", got, want)
	}
}

func TestTotalByCategoryNotFound(t *testing.T) {
	list := testData()
	got := totalByCategory(list, "pen")
	want := 0.0
	if got != want {
		t.Errorf("totalBuCategotyNotfound(pen) = %v, want %v", got, want)
	}
}
