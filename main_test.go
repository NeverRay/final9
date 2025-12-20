package main

// Пишите тесты в этом файле
import (
	"fmt"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want []int
	}{
		{
			name: "size=0",
			size: 0,
			want: nil,
		},
		{
			name: "size=negative",
			size: -5,
			want: nil,
		},
		{
			name: "size=1",
			size: 1,
			want: []int{42},
		},
		{
			name: "size=5",
			size: 5,
			want: make([]int, 5),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if tt.size <= 0 {
				if got != nil {
					t.Errorf("generateRandomElements(%d) = %v, want nil", tt.size, got)
				}
				return
			}

			if len(got) != tt.size {
				t.Errorf("generateRandomElements(%d) len = %d, want %d", tt.size, len(got), tt.size)
			}

			for i, v := range got {
				if v <= 0 {
					t.Errorf("generateRandomElements(%d)[%d] = %d, want > 0", tt.size, i, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "single element",
			data: []int{42},
			want: 42,
		},
		{
			name: "two elements",
			data: []int{10, 20},
			want: 20,
		},
		{
			name: "descending",
			data: []int{100, 90, 80, 70},
			want: 100,
		},
		{
			name: "ascending",
			data: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "all equal",
			data: []int{7, 7, 7},
			want: 7,
		},
		{
			name: "with max at end",
			data: []int{1, 2, 1000},
			want: 1000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "empty",
			data: []int{},
			want: 0,
		},
		{
			name: "single",
			data: []int{42},
			want: 42,
		},
		{
			name: "few elements (less than CHUNKS)",
			data: []int{3, 1, 4, 1, 5},
			want: 5,
		},
		{
			name: "exact multiple of CHUNKS",
			data: []int{1, 2, 3, 4, 5, 6, 7, 8},
			want: 8,
		},
		{
			name: "non-divisible",
			data: []int{10, 1, 2, 3, 4, 5, 6, 7, 8, 9}, // 10 эл-тов → чанки: 1+1+1+1+1+1+1+3
			want: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks(%v) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaximumVsMaxChunks(t *testing.T) {
	testData := [][]int{
		{},
		{1},
		{5, 3},
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		{100, 99, 101, 1, 2, 3, 4, 5, 200, 6, 7, 8, 9, 10},
	}

	for i, data := range testData {
		t.Run(fmt.Sprintf("case-%d", i), func(t *testing.T) {
			want := maximum(data)
			got := maxChunks(data)
			if got != want {
				t.Errorf("maxChunks(%v) = %v, want %v (from maximum)", data, got, want)
			}
		})
	}
}
