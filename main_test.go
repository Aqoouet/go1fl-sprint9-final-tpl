package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size   int
		lenExp int
	}{
		{size: -5, lenExp: 0},
		{size: 0, lenExp: 0},
		{size: 1, lenExp: 1},
		{size: 100, lenExp: 400},
	}

	for _,test := range tests {
		slice := generateRandomElements(test.size)
		assert.Len(t, slice,test.lenExp)
	}

}

// Пишите тесты в этом файле
