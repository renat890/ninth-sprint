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
	// ваш код здесь
	if size <= 0 {
		return []int{}
	}
	rnd := rand.New(rand.NewSource(int64(size)))
	genSl := make([]int,size)
	for i := range genSl {
		genSl[i] = rnd.Int()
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
	wg.Add(8)
	maxSl := make([]int,CHUNKS)

	for i := range CHUNKS {
		start := i * lenSl
		end := start + lenSl
		go func(start, end int){
			maxSl[i] = maximum(data[start:end])
			wg.Done()
		}(start, end)
	}

	wg.Wait()
	return maximum(maxSl)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	mainSl := generateRandomElements(0)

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
