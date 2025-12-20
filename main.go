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
		return nil
	}
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rand.Intn(1_000_000_000) + 1
	}
	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	n := len(data)
	if n == 0 {
		return 0
	}
	if n < CHUNKS {
		return maximum(data)
	}

	chunkSize := n / CHUNKS
	maxima := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = n
		}

		go func(idx int, s, e int) {
			defer wg.Done()
			maxima[idx] = maximum(data[s:e])
		}(i, start, end)
	}

	wg.Wait()

	return maximum(maxima)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	startGen := time.Now()
	data := generateRandomElements(SIZE)
	elapsedGen := time.Since(startGen).Microseconds()
	fmt.Printf("\nГенерация завершена за %d мкс\n", elapsedGen)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	startSingle := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startSingle).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxSingle, elapsedSingle)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	startMulti := time.Now()
	maxMulti := maxChunks(data)
	elapsedMulti := time.Since(startMulti).Microseconds()
	fmt.Printf("\nМаксимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxMulti, elapsedMulti)

	if maxSingle != maxMulti {
		fmt.Println("Ошибка: результаты однопоточного и многопоточного поиска не совпадают!")
	} else {
		fmt.Println("Результаты совпадают.")
	}
}
