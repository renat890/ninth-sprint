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
	LIMIT  = 100_000_000
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// ваш код здесь
	if size <= 0 {
		return []int{}
	}
	genSl := make([]int, size)
	for i := range genSl {
		genSl[i] = rand.Intn(LIMIT)
	}
	return genSl
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) <= 0 {
		return 0
	}
	lenSl := len(data) / CHUNKS

	var wg sync.WaitGroup
	wg.Add(CHUNKS)
	maxSl := make([]int, CHUNKS)

	for i := range CHUNKS {
		start := i * lenSl
		end := start + lenSl
		if i == (CHUNKS - 1) {
			end = len(data)
		}
		go func(nums []int) {
			maxSl[i] = maximum(nums)
			wg.Done()
		}(data[start:end])
	}

	wg.Wait()
	return maximum(maxSl)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	mainSl := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	startTime := time.Now()
	maxNum := maximum(mainSl)
	elapsed := time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxNum, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	startTime = time.Now()
	maxNum = maxChunks(mainSl)
	elapsed = time.Since(startTime).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxNum, elapsed)
}
