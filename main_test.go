package main

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	testCases := map[string]int{
		"slice with random elements": rand.Intn(100) + 1,
		"slice witho zero elements":  0,
	}
	for name, val := range testCases {
		t.Run(name, func(t *testing.T) {
			result := generateRandomElements(val)
			assert.Len(t, result, val)
		})
	}

}

func TestMaximum(t *testing.T) {
	testCases := map[int][]int{
		1: {1},
		3: {1, 3, 2},
		0: {},
	}
	for expectedMax, data := range testCases {
		t.Run(fmt.Sprintf("test with expected max: %d", expectedMax), func(t *testing.T) {
			result := maximum(data)
			assert.Equal(t, expectedMax, result)
		})
	}
}



func TestMaxChunks(t *testing.T) {
	type tc struct {
		value []int
		expect int
	}
	testCases := []tc{
		{
			value: []int{1},
			expect: 1,
		},
		{
			value: []int{1, 3, 2, 5, 6, 7, 8},
			expect: 8,
		},
		{
			value: []int{},
			expect: 0,
		},
		{
			value: nil,
			expect: 0,
		},
		{
			value: []int{1,2,3,4,5,6,7},
			expect: 7,
		},
		{
			value: []int{1,2,3,4,5,6,7,8,9},
			expect: 9,
		},
		{
			value: []int{1,1,1,1},
			expect: 1,
		},
	}
	for _, data := range testCases {
		t.Run(fmt.Sprintf("test with expected max: %d", data.expect), func(t *testing.T) {
			result := maxChunks(data.value)
			assert.Equal(t, data.expect, result)
		})
	}
}

