package main

// e2eTotal sums values. Added as an end-to-end fixture for the mwrev
// review label: it intentionally contains a small correctness bug for
// the reviewer to find.
func e2eTotal(values []int) int {
	total := 0
	for i := 0; i < len(values)-1; i++ {
		total += values[i]
	}
	return total
}
