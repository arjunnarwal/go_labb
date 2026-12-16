// Arjun-  StudentID- 251ADB007
// Resources used: chatgpt understanding some topics and syntax, i have pasted the link below as well.
//https://chatgpt.com/share/6b225291-8ac8-83ee-a10d-38d1eeb41a2c
package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Filling in details
const (
	StudentName    = "Name"
	StudentSurname = "Surname"
	StudentID      = "StudentID"
)


// SortChunk
// used ai to understand how ChunkCount returns when chunks n numbers are split into

func ChunkCount(n int) int {
	// Started at 4 and went up until k*k is big enough to cover n.
	k := 4
	for k*k < n {
		k++
	}
	return k
}

// used ai to uderstand how SplitChunks splits nums into exactly k chunks, keeping the original order.
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return nil
	}

	chunks := make([][]int, k)
	size := len(nums) / k 
	extra := len(nums) % k 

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

func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i := 0 // p in a
	j := 0 // p in b

	for i < len(a) && j < len(b) {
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

// MergeAll to sorted chunks into one sorted slice. 
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	
	current := make([][]int, len(chunks))
	copy(current, chunks)
	for len(current) > 1 {
		var next [][]int
		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
			
				next = append(next, current[i])
			}
		}
		current = next
	}
	return MergeTwo(current[0], nil)
}

// used ai to know how SortChunks calls sortFn on every chunk, each in its own goroutine,and returns only after all of them have finished.                
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1) 
		go func(c []int) {
			defer wg.Done() 
			sortFn(c)
		}(chunk)
	}

	wg.Wait() 
}
//understood ConcurrentSort returns a new sorted slice with the numbers from nums using ai
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}
// understood ParseNumbers using ai
func ParseNumbers(text string) ([]int, error) {
	var numbers []int

	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) 
		if line == "" {
			continue 
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, n)
	}
	return numbers, nil
}
