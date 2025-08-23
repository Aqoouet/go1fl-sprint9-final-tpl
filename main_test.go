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
		{size: 100, lenExp: 100},
	}

	for _,test := range tests {
		slice := generateRandomElements(test.size)
		assert.Len(t, slice,test.lenExp)
	}

}

func TestMaximum(t *testing.T) {
    tests := []struct {
        slice []int
        maxElm int} {
            {[]int{},0},
            {[]int{45}, 45},
            {[]int{0, 43,4}, 43},
            {nil,0},
            {[]int{9,5,78,0,1,9,4,11},78},
            {[]int{9,5,78,0,1,9,4,11,0,43,4},78},
        }

        for _, test := range tests {
            maxElm := maximum (test.slice)
            maxElmChunks := maxChunks(test.slice)
            assert.Equal(t, test.maxElm,maxElm)
            assert.Equal(t, test.maxElm,maxElmChunks)
        }

}



