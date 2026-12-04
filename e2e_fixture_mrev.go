package main

// e2eInitial returns the first character of s. Added as an end-to-end
// fixture for the mrev review label: it intentionally contains a small
// correctness bug for the reviewer to find.
func e2eInitial(s string) string {
	if s == "" {
		return ""
	}
	return s[1:2]
}
