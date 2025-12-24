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

// generateRandomElements генерирует слайс случайных положительных целых чисел
func generateRandomElements(size int) []int {
	// Обработка крайнего случая
	if size <= 0 {
		return []int{}
	}

	// Инициализация генератора случайных чисел с уникальным сидом
	randSource := rand.NewSource(time.Now().UnixNano())
	random := rand.New(randSource)

	// Создание слайса заданного размера
	data := make([]int, size)

	// Заполнение слайса случайными числами
	for i := 0; i < size; i++ {
		// Генерируем положительные числа (используем Intn для ограничения диапазона)
		data[i] = random.Intn(1_000_000_000)
	}

	return data
}

// maximum находит максимальное значение в слайсе (однопоточная версия)
func maximum(data []int) int {
	// Обработка крайних случаев
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}

	// Инициализируем максимум первым элементом
	maxVal := data[0]

	// Проходим по всем элементам слайса
	for i := 1; i < len(data); i++ {
		if data[i] > maxVal {
			maxVal = data[i]
		}
	}

	return maxVal
}

// maxChunks находит максимальное значение с использованием многопоточности
func maxChunks(data []int) int {
	// Обработка крайних случаев
	if len(data) == 0 {
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}

	// Если элементов меньше, чем частей, используем однопоточный вариант
	if len(data) <= CHUNKS {
		return maximum(data)
	}

	// Определяем размер каждой части
	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		chunkSize = 1
	}

	// Определяем фактическое количество частей (может быть меньше CHUNKS)
	actualChunks := CHUNKS
	if len(data)/chunkSize < CHUNKS {
		actualChunks = len(data) / chunkSize
		if len(data)%chunkSize != 0 {
			actualChunks++
		}
	}

	// Создаем слайс для хранения максимумов каждой части
	maxValues := make([]int, actualChunks)

	// Используем WaitGroup для ожидания завершения всех горутин
	var wg sync.WaitGroup
	wg.Add(actualChunks)

	// Запускаем горутины для обработки каждой части
	for i := 0; i < actualChunks; i++ {
		// Вычисляем границы текущей части
		start := i * chunkSize
		end := start + chunkSize

		// Для последней части берем все оставшиеся элементы
		if i == actualChunks-1 {
			end = len(data)
		}

		// Убеждаемся, что end не выходит за пределы слайса
		if end > len(data) {
			end = len(data)
		}

		// Запускаем горутину для обработки текущей части
		go func(chunkIndex int, chunkData []int) {
			defer wg.Done()

			// Находим максимум в текущей части
			chunkMax := chunkData[0]
			for j := 1; j < len(chunkData); j++ {
				if chunkData[j] > chunkMax {
					chunkMax = chunkData[j]
				}
			}

			// Сохраняем результат
			maxValues[chunkIndex] = chunkMax
		}(i, data[start:end])
	}

	// Ждем завершения всех горутин
	wg.Wait()

	// Находим максимальное значение среди всех частей
	finalMax := maxValues[0]
	for i := 1; i < len(maxValues); i++ {
		if maxValues[i] > finalMax {
			finalMax = maxValues[i]
		}
	}

	return finalMax
}

func main() {
	// Генерация данных
	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	startGen := time.Now()
	data := generateRandomElements(SIZE)
	elapsedGen := time.Since(startGen)
	fmt.Printf("Генерация завершена за %v\n\n", elapsedGen)

	// Однопоточный поиск
	fmt.Println("Ищем максимальное значение в один поток...")
	startSingle := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startSingle)

	fmt.Printf("Максимальное значение элемента: %d\n", maxSingle)
	fmt.Printf("Время поиска: %d микросекунд\n\n", elapsedSingle.Microseconds())

	// Многопоточный поиск
	fmt.Printf("Ищем максимальное значение в %d потоков...\n", CHUNKS)
	startMulti := time.Now()
	maxMulti := maxChunks(data)
	elapsedMulti := time.Since(startMulti)

	fmt.Printf("Максимальное значение элемента: %d\n", maxMulti)
	fmt.Printf("Время поиска: %d микросекунд\n\n", elapsedMulti.Microseconds())

	// Сравнение результатов и производительности
	fmt.Println("Сравнение результатов:")
	fmt.Printf("Однопоточный результат: %d\n", maxSingle)
	fmt.Printf("Многопоточный результат: %d\n", maxMulti)
	fmt.Printf("Результаты совпадают: %v\n", maxSingle == maxMulti)

	if elapsedMulti.Microseconds() > 0 {
		speedup := float64(elapsedSingle.Microseconds()) / float64(elapsedMulti.Microseconds())
		fmt.Printf("Ускорение: %.2f раз\n", speedup)
	} else {
		fmt.Println("Время выполнения слишком мало для вычисления ускорения")
	}
}
