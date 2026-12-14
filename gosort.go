// Amir Asakeev 251ADC002
// Resources used: Go documentation for language features using and LSP quick fixes from VSCode IDE,
// Google Gemini Hydrogen (Medium) antigravity cli (no web URL upload or share feature, just pasted responses directly into comments)
// sync official documentation https://pkg.go.dev/sync#WaitGroup

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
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

	// used "https://pkg.go.dev/sync#WaitGroup"

	// AI (Gemini): prompt "how to use wait group in go?"
	// AI (Gemini): response "Mental Model: An Atomic Counter
	// var waitGroup sync.WaitGroup — creates a zero-initialized, concurrency-safe counter (starts at 0).
	// waitGroup.Add(1) — increments the counter by 1 in the parent goroutine before go func(...) launches.
	// defer waitGroup.Done() — decrements the counter by 1 when that goroutine finishes (defer ensures it still runs even if sortFn panics).
	// waitGroup.Wait() — blocks SortChunks until the counter hits 0.
	// Two Exam-Relevant Pitfalls
	// Never copy a WaitGroup by value: if you ever pass one into a helper function, pass a pointer (*sync.WaitGroup), never sync.WaitGroup by value.
	// Keep Add/Done (Go 1.22 compatible): your go.mod targets Go 1.22, so Add(1) + defer Done() + Wait() is the right portable pattern, and passing (chunk) into func(c []int) makes the slice argument explicit."

	var waitGroup sync.WaitGroup
	for _, chunk := range chunks {
		waitGroup.Add(1)
		go func(c []int) {
			defer waitGroup.Done()
			sortFn(c)
		}(chunk)
	}
	waitGroup.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	k := ChunkCount(len(nums))
	chunks := SplitChunks(nums, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	nums := make([]int, 0, len(lines))

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Asked AI (Gemini) what function exactly would be better to use from `strconv`,
		// provided this "https://pkg.go.dev/strconv#Atoi" that is shortcut of "https://pkg.go.dev/strconv#ParseInt"
		val, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q: %w", i+1, trimmed, err)
		}
		nums = append(nums, val)
	}
	return nums, nil
}

// Asked AI (Gemini) Antigravity CLI to check and test code against tests
