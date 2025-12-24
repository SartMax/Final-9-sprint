package main

import (
	"testing"
)

// TestGenerateRandomElements тестирует функцию generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Zero size", 0, 0},
		{"Size 1", 1, 1},
		{"Size 10", 10, 10},
		{"Size 100", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.expected {
				t.Errorf("generateRandomElements(%d) = слайс длины %d, ожидалось %d",
					tt.size, len(result), tt.expected)
			}
		})
	}
}

// TestMaximum тестирует функцию maximum
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{5}, 5},
		{"Multiple elements", []int{1, 2, 3, 4, 5}, 5},
		{"Negative numbers", []int{-10, -5, -1, -20}, -1},
		{"All same", []int{7, 7, 7, 7}, 7},
		{"Maximum at start", []int{100, 1, 2, 3}, 100},
		{"Maximum at end", []int{1, 2, 3, 100}, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("maximum(%v) = %d, ожидалось %d",
					tt.data, result, tt.expected)
			}
		})
	}
}

// TestMaxChunks тестирует функцию maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{5}, 5},
		{"Less than CHUNKS elements", []int{1, 2, 3, 4}, 4},
		{"Exactly CHUNKS elements", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"Multiple of CHUNKS", []int{
			1, 2, 3, 4, 5, 6, 7, 8,
			9, 10, 11, 12, 13, 14, 15, 16,
		}, 16},
		{"Maximum in first chunk", []int{
			100, 1, 2, 3, 4, 5, 6, 7,
			8, 9, 10, 11, 12, 13, 14, 15,
		}, 100},
		{"Maximum in last chunk", []int{
			1, 2, 3, 4, 5, 6, 7, 8,
			9, 10, 11, 12, 13, 14, 15, 100,
		}, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			if result != tt.expected {
				t.Errorf("maxChunks(%v) = %d, ожидалось %d",
					tt.data, result, tt.expected)
			}
		})
	}
}

// BenchmarkMaximum бенчмарк для однопоточного поиска
func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

// BenchmarkMaxChunks бенчмарк для многопоточного поиска
func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}
