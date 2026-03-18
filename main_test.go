package main

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_generateRandomElements(t *testing.T) {
	var result []int

	result = generateRandomElements(-1)
	assert.Nil(t, result)

	result = generateRandomElements(0)
	assert.Nil(t, result)

	len := 1
	empty := make([]int, len)

	result = generateRandomElements(len)
	assert.Len(t, result, len)
	assert.NotEqual(t, empty, result)

	len = 100000
	empty = make([]int, len)

	result = generateRandomElements(len)
	assert.Len(t, result, len)
	assert.NotEqual(t, empty, result)
}

func Test_maximum(t *testing.T) {
	var tests = []struct {
		value  []int
		wanted int
	}{
		{value: []int{1, 5, 4, 3, 6}, wanted: 6},
		{value: []int{-2, -10, -12, -50, -23}, wanted: -2},
		{value: []int{1}, wanted: 1},
		{value: []int{}, wanted: 0},
		{value: []int{7, 7, 7}, wanted: 7},
	}

	for _, test := range tests {
		assert.Equal(t, test.wanted, maximum(test.value))
	}
}

func Test_maxChunks(t *testing.T) {
	var tests = []struct {
		value  []int
		wanted int
	}{
		{value: []int{1, 5, 4, 3, 6}, wanted: 6},
		{value: []int{-2, -10, -12, -50, -23}, wanted: -2},
		{value: []int{1}, wanted: 1},
		{value: []int{}, wanted: 0},
		{value: []int{7, 7, 7}, wanted: 7},
	}

	for _, test := range tests {
		assert.Equal(t, test.wanted, maximum(test.value))
	}

	lessThanChunks := int(rand.Int63n(CHUNKS))
	rands := generateRandomElements(lessThanChunks)
	max := maximum(rands)

	assert.Equal(t, max, maxChunks(rands))

	moreThanChunks := int(rand.Int63n(CHUNKS)) + CHUNKS
	rands = generateRandomElements(moreThanChunks)
	max = maximum(rands)

	assert.Equal(t, max, maxChunks(rands))

	assert.Empty(t, maxChunks([]int{}))
}
