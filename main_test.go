package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"zero size", 0},
		{"small size", 10},
		{"medium size", 1000},
		{"large size", 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			assert.Len(t, result, tt.size, "Длина слайса должна соответствовать с переданным размером")
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"all same", []int{7, 7, 7, 7}, 7},
		{"with zero", []int{0, 5, 2}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			assert.Equal(t, tt.expected, result, "Максимальное значение должно соответствовать ожидаемому")
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements divisible by chunks", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"multiple elements not divisible by chunks", []int{1, 2, 3, 4, 5}, 5},
		{"all same", []int{5, 5, 5, 5, 5, 5, 5, 5}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			assert.Equal(t, tt.expected, result, "MaxChunks должен соответствовать ожидаемому")
		})
	}
}

func TestConsistency(t *testing.T) {
	data := generateRandomElements(1000)

	assert.Equal(t, maximum(data), maxChunks(data), "Результаты maximum() и maxChunks() должны быть последовательными")
}

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}
