package main

import (
	"fmt"
    "time"
    "math/rand"
    "sync"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

type SafeSlice struct {
    mu sync.Mutex
    slice []int
}

// safe append operation for adding of maximum per chunk
func (s *SafeSlice) Append (val int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.slice = append(s.slice, val)
}


// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {

    if size <=0 {
        return []int{}
    }


	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	result := make([]int, 0, size)

	for i := 0; i < size; i++ {
		result = append(result, r.Int())
	}

	return result

}

//maximum returns the maximum number of elements.
func maximum(data []int) int {

    if len(data)  == 0 {
        return 0
    }

    maxElm := data[0]

    for i:=1; i<len(data); i++ {

        if data[i]>maxElm {
            maxElm =data[i]
        }

    } 

    return maxElm

}

//maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
    if len(data) == 0 {
        return 0
    }

    var wg sync.WaitGroup
    chunkSize := len(data) / CHUNKS
    maximums := SafeSlice{}

    for i := 0; i < CHUNKS; i++ {
        wg.Add(1)
        go func(chunkIndex int) {
            defer wg.Done()
            
            start := chunkIndex * chunkSize
            end := start + chunkSize
            
            if chunkIndex == CHUNKS-1 {
                end = len(data)
            }
            
            if start < len(data) {
                localMax := maximum(data[start:end])
                maximums.Append(localMax)
            }
        }(i)
    }

    wg.Wait()

    return maximum(maximums.slice)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	s:=generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
    start:= time.Now()
	max := maximum(s)
    elapsed:= time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %v ms\n", max, elapsed.Milliseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	
    start= time.Now()
	max = maxChunks(s)
    elapsed= time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
}
