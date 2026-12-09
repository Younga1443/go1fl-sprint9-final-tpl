package main

import (
	"fmt"
	"log"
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
	if size <= 0 { // обработка ошибки
		log.Print("len slice is zero or below zero")
		return nil
	}

	randSlice := make([]int, size) // создаем слайс размером SIZE

	for i := range randSlice { // перебираем пока пустой слайс
		randSlice[i] = rand.Intn(1_000_000) + 1 // в каждый индекс i пишем рандомное число от 1 до 1 млн
	}
	return randSlice // возвращаем слайс
}

// maximum returns the maximum number of elements.
func maximum(data []int) int { // функция для вычисления максимума в любой последовательности
	if len(data) == 0 {
		log.Print("len slice is zero or below zero")
		return 0
	}
	if len(data) == 1 {
		log.Print("len slice is one")
		return data[0]
	}

	maxVal := data[0]
	for _, v := range data {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		log.Print("len slice is zero or below zero")
		return 0
	}
	if len(data) == 1 {
		log.Print("len slice is one")
		return data[0]
	}
	if len(data) < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup

	chunksSlice := make([]int, CHUNKS) // слайс для 8 макс цифр в 8 срезах
	chunkSize := len(data) / CHUNKS    // сколько элементов в одном срезе

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize   // начало перебора каждого среза
		end := start + chunkSize // конец перебора каждого среза
		if i == CHUNKS-1 {       // последний срез, если есть остаток, берет все элементы слайса до конца
			end = len(data)
		}
		wg.Add(1)                     // увеличиваем счетчик для каждой горутины
		go func(i int, chunk []int) { // горутина принимает номер среза и сам срез(от какого до какого индекса искать максимум)
			defer wg.Done()                 // при завершении горутины уменьшаем счетчик на 1
			chunksSlice[i] = maximum(chunk) // записываем максимальное значение из одного среза
		}(i, data[start:end]) // передаем номер среза и сам срез
	}

	wg.Wait()                   // ждем обнуления счетчика
	return maximum(chunksSlice) // отдаем максимальное значение из 8 макс значений полученных из 8 срезов
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	randSlice := generateRandomElements(SIZE)

	fmt.Println("\nИщем максимальное значение в один поток")
	// ваш код здесь
	startT := time.Now()
	max := maximum(randSlice)
	elapsed := time.Now().Sub(startT).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	startT = time.Now()
	max = maxChunks(randSlice)
	elapsed = time.Now().Sub(startT).Milliseconds()

	fmt.Printf("\nМаксимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
