// Package main содержит юнит-тесты для проверки однопоточного и многопоточного поиска максимума.
package main

import (
	"testing"
)

// TestGenerateRandomElements проверяет, что слайс создаётся нужного размера и программа не падает, если передали 0 или минус.
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "Генерация стандартного слайса из 100 элементов",
			size: 100,
			want: 100,
		},
		{
			name: "Передача нулевого размера слайса",
			size: 0,
			want: 0,
		},
		{
			name: "Передача отрицательного размера слайса",
			size: -5,
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := generateRandomElements(tt.size)
			if len(res) != tt.want {
				t.Errorf("generateRandomElements(%d) вернул длину %d, ожидали %d", tt.size, len(res), tt.want)
			}
		})
	}
}

// TestMaximum проверяет обычный поиск максимального числа и то, что код не ломается на пустом слайсе или одном элементе.
func TestMaximum(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
		want  int
	}{
		{
			name:  "Поиск числа в обычном заполненном слайсе",
			slice: []int{10, 45, 3, 99, 14, 2},
			want:  99,
		},
		{
			name:  "Поиск числа в слайсе из одного элемента",
			slice: []int{42},
			want:  42,
		},
		{
			name:  "Поиск числа в пустом слайсе",
			slice: []int{},
			want:  0,
		},
		{
			name:  "Поиск числа в слайсе с одинаковыми элементами",
			slice: []int{5, 5, 5, 5},
			want:  5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.slice)
			if got != tt.want {
				t.Errorf("maximum() = %d, ожидали %d", got, tt.want)
			}
		})
	}
}

// TestMaxChunks проверяем, как работает поиск в несколько потоков на разных массивах.
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name  string
		slice []int
		want  int
	}{
		{
			name:  "Массив кратен 8",
			slice: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 777, 13, 14, 15, 16},
			want:  777,
		},
		{
			name:  "Массив не кратен 8",
			slice: []int{5, 12, 3, 8, 4, 9, 1, 2, 10, 11, 999},
			want:  999,
		},
		{
			name:  "Элементов в массиве меньше, чем горутин",
			slice: []int{5, 25, 10},
			want:  25,
		},
		{
			name:  "Пустой слайс",
			slice: []int{},
			want:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.slice)
			if got != tt.want {
				t.Errorf("maxChunks() = %d, ожидали %d", got, tt.want)
			}
		})
	}
}
