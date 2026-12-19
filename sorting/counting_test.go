package sorting_test

import (
	"slices"
	"sorting"
	"testing"
)

func TestCounting(t *testing.T) {
	cases := []struct {
		name        string
		input, want []int
	}{
		{"nil", nil, nil},
		{"empty", []int{}, []int{}},
		{"single", []int{42}, []int{42}},
		{"two reversed", []int{5, 1}, []int{1, 5}},
		{"already sorted", []int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{"reverse sorted", []int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{"all equal", []int{8, 8, 8}, []int{8, 8, 8}},
		{"only negatives", []int{-1, -3, -2, -3}, []int{-3, -3, -2, -1}},
		{"mixed signs and duplicates", []int{7, 7, -2, 4, 0, -2}, []int{-2, -2, 0, 4, 7, 7}},
		{"sparse values", []int{1_000_000_000, 0, -1_000_000_000}, []int{-1_000_000_000, 0, 1_000_000_000}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := sorting.Counting(tc.input); !slices.Equal(got, tc.want) {
				t.Fatalf("Counting(%v) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
