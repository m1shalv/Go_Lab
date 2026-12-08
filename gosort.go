//Mihails Sazonovs 251RDC077
//There is a link to all my chats during completing this lab, which I collected in one project.
//Resources used: ChatGPT (OpenaAI) - https://chatgpt.com/g/g-p-6b17c4f1fbac8191bc4316ebf9383e0b-go-lab/project
//The conversations with ChatGPT were conducted in Russian, while the project code, comments and documentation were written in English.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Mihails"
	StudentSurname = "Sazonovs"
	StudentID      = "251RDC077"
)

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)

// AI (ChatGPT): Prompt summary: "Explain how to calculate the ceiling
// of the square root of a number in Go, with a minimum value of 4."
// Used the explanation to understand the math.Sqrt and math.Ceil functions.
// Implementation was written by me.
func ChunkCount(n int) int {

	square := math.Sqrt(float64(n))
	count := math.Ceil(square)

	if count < 4 {
		return 4
	} else {
		return int(count)
	}
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)

// AI (ChatGPT): Prompt summary: "Explain how to divide a slice into
// k chunks with sizes differing by at most one."
// Used guidance about integer division, remainder and slice boundaries.
// Implementation was written by me.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, 0, k)

	base := len(nums) / k
	remainder := len(nums) % k

	start := 0

	for i := 0; i < k; i++ {
		size := base

		if i < remainder {
			size++
		}

		end := start + size

		chunks = append(chunks, nums[start:end])

		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)

// AI (ChatGPT): Prompt summary: "Explain how to merge two sorted slices
// using two indexes without modifying the original slices."
// Used the explanation of the two-index approach.
// Implementation was written by me.
func MergeTwo(a, b []int) []int {
	result := []int{}

	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	for i < len(a) {
		result = append(result, a[i])
		i++
	}

	for j < len(b) {
		result = append(result, b[j])
		j++
	}

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)

// AI (ChatGPT): Prompt summary: "Explain how to merge multiple sorted
// slices using the MergeTwo function."
// Used guidance about repeatedly merging the chunks.
// Implementation was written by me.
func MergeAll(chunks [][]int) []int {
	result := []int{}

	for i := 0; i < len(chunks); i++ {
		result = MergeTwo(result, chunks[i])
	}

	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)

// AI (ChatGPT): Prompt summary: "Explain how to sort multiple slices
// concurrently using goroutines and sync.WaitGroup."
// Used guidance about WaitGroup.Add, Done and Wait.
// Implementation was written by me.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	wg.Add(len(chunks))

	for i := 0; i < len(chunks); i++ {
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunks[i])
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)

// AI (ChatGPT): Prompt summary: "Guide me through implementing
// ConcurrentSort using the previously created functions."
// Used guidance about copying slices to avoid modifying the original input.
// Implementation was written by me.
func ConcurrentSort(nums []int) []int {
	cloned := make([]int, len(nums))
	copy(cloned, nums)

	k := ChunkCount(len(cloned))

	chunks := SplitChunks(cloned, k)

	SortChunks(chunks, SortChunk)

	result := MergeAll(chunks)

	return result
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)

// AI (ChatGPT): Prompt summary: "Guide me through parsing integers
// from text line by line, skipping empty lines and handling errors."
// Used explanations of strings.Split, strings.TrimSpace, strconv.Atoi
// and fmt.Errorf.
// Implementation was written by me.
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")

	numbers := []int{}

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf("Line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, number)
	}
	return numbers, nil
}
