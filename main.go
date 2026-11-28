// Package main находит максимальное значение в большом массиве с помощью горутин.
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

// generateRandomElements генерирует случайные числа и записывает их в слайс.
func generateRandomElements(size int) []int {
	// Обрабатываем крайний случай - если размер слайса равен 0 или меньше.
	if size <= 0 {
		return []int{}
	}

	// Создаем слайс нужного размера.
	elements := make([]int, size)

	// Заполняем слайс случайными положительными числами.
	for i := 0; i < size; i++ {
		elements[i] = rand.Intn(100_000_000) + 1
	}
	return elements
}

// maximum возвращает максимальное число в слайсе. Защищена от паники.
func maximum(data []int) int {
	// Обрабатываем крайний случай пустого слайса.
	if len(data) == 0 {
		return 0
	}

	// Берём первое число за стартовый максимум.
	maxVal := data[0]

	// Пробегаемся по всему слайсу, чтобы найти число побольше.
	for _, val := range data {
		if val > maxVal {
			maxVal = val
		}
	}
	return maxVal
}

// maxChunks находит максимальное значение в слайсе, разделяя его на части.
func maxChunks(data []int) int {
	// Обрабатываем крайний случай пустого слайса.
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	// Создаем новый слайс из 8 максимальных значений для каждого среза.
	chunksMax := make([]int, CHUNKS)

	// Чтобы вычислить размер среза - делим длину слайса на 8 равных частей.
	chunkSize := len(data) / CHUNKS

	// Создаем переменную типа sync.WaitGroup, чтобы следить за горутинами и дождаться, когда они закончат работу.
	var wg sync.WaitGroup

	// Для запуска горутин используем цикл.
	for i := 0; i < CHUNKS; i++ {
		// Находим начальный индекс среза.
		start := i * chunkSize

		// Находим конечный индекс среза.
		end := start + chunkSize

		// Последний кусок забирает весь остаток данных до конца слайса.
		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)

		// Запускаем анонимную функцию асинхронно для каждого куска данных.
		// Передаем индекс i внутрь функции, чтобы его значение не перезаписалось в цикле.
		go func(chunkIdx int, subSlice []int) {
			defer wg.Done()
			chunksMax[chunkIdx] = maximum(subSlice)
		}(i, data[start:end])
	}

	wg.Wait()

	return maximum(chunksMax)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	elements := generateRandomElements(SIZE)
	if len(elements) == 0 {
		fmt.Println("не удалось сгенерировать элементы")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	startSingle := time.Now()
	maxSingle := maximum(elements)
	elapsedSingle := time.Since(startSingle).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxSingle, elapsedSingle)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startMulti := time.Now()
	maxMulti := maxChunks(elements)
	elapsedMulti := time.Since(startMulti).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxMulti, elapsedMulti)
}
