// Amir Asakeev 251ADC002
// Resources used: Go documentation for language features using and LSP quick fixes from VSCode IDE,
// Google Gemini Hydragen (Medium) antigravity cli (no web URL uppload or share feature, just pasted responses directly into commentss)

package main

import (
	"math"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Amir"
	StudentSurname = "Asakeev"
	StudentID      = "251ADC002"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	c := int(math.Ceil(math.Sqrt(float64(n))))
	if c < 4 {
		return 4
	}
	return c
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	numsLength := len(nums)
	base := numsLength / k
	rem := numsLength % k
	chunks := make([][]int, k)
	start := 0

	for i := range k {
		size := base
		if i < rem {
			size++
		}
		chunk := make([]int, size)
		copy(chunk, nums[start:start+size])
		chunks[i] = chunk
		start += size
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	aLength := len(a)
	bLength := len(b)
	result := make([]int, 0, aLength+bLength)

	i, j := 0, 0
	for i < aLength && j < bLength {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	chunksLength := len(chunks)
	if chunksLength == 0 {
		return []int{}
	}
	if chunksLength == 1 {
		result := make([]int, len(chunks[0]))
		copy(result, chunks[0])
		return result
	}

	current := make([][]int, chunksLength)
	copy(current, chunks)

	// AI (Gemini): prompt "why not use currentLength = len(current) and refer to it and just use len(current) directly"
	// AI (Gemini): response "No desynchronization: the length is always derived from the current state (the "source of truth").
	// No performance overhead: in Go, `len(slice)` operates in O(1) time—it simply reads values ​​from the slice header, rather than iterating over the elements."
	// Personally didn't knew that deep difference of cost.
	for len(current) > 1 {
		next := make([][]int, 0, (len(current)+1)/2)

		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}
		current = next
	}

	return current[0]
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	return nil
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
