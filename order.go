package main

import "math"

// moveItems moves the element at from to index to, shifting the items in between.
func moveItems[T any](items []T, from, to int) []T {
	if from == to || from < 0 || to < 0 || from >= len(items) || to >= len(items) {
		return items
	}
	it := items[from]
	if from < to {
		copy(items[from:to], items[from+1:to+1])
	} else {
		copy(items[to+1:from+1], items[to:from])
	}
	items[to] = it
	return items
}

// dragTarget maps a vertical drag distance to a destination index.
// rowH is the row height in pixels. dy is the pointer movement since press.
func dragTarget(from, n int, dy, rowH float32) int {
	if n <= 0 {
		return 0
	}
	if rowH < 1 {
		rowH = 1
	}
	shift := int(math.Round(float64(dy / rowH)))
	to := from + shift
	if to < 0 {
		to = 0
	}
	if to >= n {
		to = n - 1
	}
	return to
}
