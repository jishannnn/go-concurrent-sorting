// Jishan KaliparambanDidesh 251ADB016
// Resources used: ChatGPT (OpenAI); conversation link: https://chatgpt.com/s/t_6b1fb741ddc081919eac0c2550993773

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Jishan"
	StudentSurname = "KaliparambanDidesh"
	StudentID      = "251ADB016"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// AI (ChatGPT) prompt: implement the required chunk-count rule from the lab sheet.
// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	count := 0
	for count*count < n {
		count++
	}
	if count < 4 {
		return 4
	}
	return count
}

// AI (ChatGPT) prompt: implement balanced splitting, with larger chunks first.
// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	if k < 1 {
		return nil
	}

	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}
		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:start+size])
		start += size
	}

	return chunks
}

// AI (ChatGPT) prompt: merge two sorted slices using two indexes, without sort/slices.
// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}

	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}

	result := append([]int(nil), chunks[0]...)
	for i := 1; i < len(chunks); i++ {
		result = MergeTwo(result, chunks[i])
	}
	return result
}

// AI (ChatGPT) prompt: run one goroutine per chunk and wait for every sort to finish.
// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	wg.Add(len(chunks))

	for _, chunk := range chunks {
		go func(current []int) {
			defer wg.Done()
			sortFn(current)
		}(chunk)
	}

	wg.Wait()
}

// AI (ChatGPT) prompt: combine chunk counting, splitting, concurrent sorting and merging; preserve nums.
// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	if len(nums) == 0 {
		return nil
	}

	copyOfNums := make([]int, len(nums))
	copy(copyOfNums, nums)

	chunkCount := ChunkCount(len(copyOfNums))
	chunks := SplitChunks(copyOfNums, chunkCount)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (ChatGPT) prompt: parse trimmed integer lines and report the first invalid line number.
// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var numbers []int
	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		numbers = append(numbers, number)
	}

	return numbers, nil
}
