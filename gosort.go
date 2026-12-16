// Name Surname StudentID
// Resources used: Claude (Anthropic AI chat) wrote the first version of all 7 functions; I read and tested every line.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Name"
	StudentSurname = "Surname"
	StudentID      = "StudentID"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	// Start at 4 and go up until k*k is big enough to cover n.
	// This gives ceil(sqrt(n)) without using floating point numbers.
	k := 4
	for k*k < n {
		k++
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return nil
	}

	chunks := make([][]int, k)
	size := len(nums) / k  // every chunk gets at least this many numbers
	extra := len(nums) % k // the first "extra" chunks get one more number

	start := 0
	for i := 0; i < k; i++ {
		length := size
		if i < extra {
			length++
		}
		chunks[i] = nums[start : start+length]
		start += length
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i := 0 // position in a
	j := 0 // position in b

	// Always take the smaller front element.
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	// One of the slices is finished; copy what is left of the other one.
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	// Work on a copy of the list of chunks, so the caller's list is not changed.
	current := make([][]int, len(chunks))
	copy(current, chunks)

	// Merge the chunks in pairs: 1+2, 3+4, 5+6 ...
	// Repeat until only one big sorted slice is left.
	for len(current) > 1 {
		var next [][]int
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				// odd one out, it waits for the next round
				next = append(next, current[i])
			}
		}
		current = next
	}

	// MergeTwo with an empty slice gives us a fresh copy.
	return MergeTwo(current[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1) // one more goroutine to wait for (before starting it!)
		go func(c []int) {
			defer wg.Done() // this goroutine is finished
			sortFn(c)
		}(chunk)
	}

	wg.Wait() // wait until every goroutine has called Done()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// Chunks are sub-slices that share memory with the slice they come from.
	// So we sort a copy and the original nums stays untouched.
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var numbers []int

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) // removes spaces, tabs and \r
		if line == "" {
			continue // blank line, skip it (but it still counts for line numbers)
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, n)
	}

	return numbers, nil
}
