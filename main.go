package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return nil
	}

	source := rand.NewSource(time.Now().Unix())
	res := make([]int, size)

	for i := range size {
		res[i] = int(source.Int63())
	}

	return res
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}

	max := data[0]

	for _, v := range data {
		if v > max {
			max = v
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}
	if len(data) < CHUNKS {
		return maximum(data)
	}

	var (
		wg           sync.WaitGroup
		maximums     []int = make([]int, CHUNKS)
		elemsInChunk int   = len(data) / CHUNKS
	)

	for i := range CHUNKS {
		left := elemsInChunk * i
		right := 0
		if i == CHUNKS-1 {
			right = len(data)
		} else {
			right = left + elemsInChunk
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			maximums[i] = maximum(data[left:right])
		}()
	}

	wg.Wait()
	return maximum(maximums)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	rands := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь

	start := time.Now()
	max := maximum(rands)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь

	start = time.Now()
	max = maxChunks(rands)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
