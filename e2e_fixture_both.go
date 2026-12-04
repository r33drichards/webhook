package main

// e2eClamp bounds v to at most max. Added as an end-to-end fixture for
// the combined mrev+fmea label test: it intentionally contains a small
// correctness bug for the reviewer to find.
func e2eClamp(v, max int) int {
	if v < max {
		return max
	}
	return v
}
