package main

// Пишите тесты в этом файле
import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size     int
		wantSize int
	}{
		{0, 0},
		{-1, 0},
		{1, 1},
		{130, 130},
	}

	for _, v := range tests {
		result := generateRandomElements(v.size)
		require.Len(t, result, v.wantSize, fmt.Sprintf("size = %d", v.size))
		for _, num := range result {
			assert.GreaterOrEqual(t, num, 1)      // больше или равно 1
			assert.LessOrEqual(t, num, 1_000_000) // меньше или равен 1 млн
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		data      []int
		maxNumber int
	}{
		{nil, 0},
		{[]int{}, 0},
		{[]int{1}, 1},
		{[]int{2, 2, 2}, 2},
		{[]int{38, 54, 2, 23, 41, 12, 865, 82}, 865},
		{[]int{4, 5, 9}, 9},
		{[]int{77, 32, 12}, 77},
		{[]int{-77, -32, -12}, -12},
		{[]int{-234, -84, -239847}, -84},
	}

	for _, v := range tests {
		assert.Equal(t, v.maxNumber, maximum(v.data), fmt.Sprintf("data = %v", v.data))
	}
}
