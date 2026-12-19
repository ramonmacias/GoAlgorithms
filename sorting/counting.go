package sorting

import "slices"

// Counting returns the values in ascending order without modifying a.
// It counts frequencies in a map, then scans the sorted result to find the
// insertion point for each group of equal values.
//
// For n input values and d distinct values, the scans and slice shifts take
// O(n*d) time in the worst case, which is O(n²) when all values are distinct.
// The frequency map uses O(d) space, and the result and temporary groups can
// use O(n) space.
//
// Classic counting sort is credited to Harold H. Seward's 1954 MIT thesis.
// It uses indexed counts and takes O(n+r) time for a key range of width r.
// The map used here stores counts only for values present in the input.
func Counting(a []int) []int {
	counters := map[int]int{}
	for _, val := range a {
		counters[val]++
	}

	res := []int{}
	for val, count := range counters {
		intermediateValues := []int{}
		for range count {
			intermediateValues = append(intermediateValues, val)
		}
		index := len(res)
		for i, existing := range res {
			if existing > val {
				index = i
				break
			}
		}
		res = slices.Insert(res, index, intermediateValues...)
	}
	return res
}
