package main

import (
	"fmt"
	"sync"
)

var mu sync.RWMutex
var wg sync.WaitGroup

func main() {
	scores := map[string]int{
		"Alice": 100,
		"Bob":   200,
	}
	const readerCount = 3
	const writerCount = 1
	wg.Add(readerCount + writerCount)
	for i := 0; i < readerCount; i++ {
		go func() {
			defer wg.Done()
			mu.RLock()
			fmt.Printf("Reader %d: %d\n", i+1, scores["Alice"])
			mu.RUnlock()
		}()
	}
	go func() {
		defer wg.Done()
		mu.Lock()
		scores["Alice"] = 500
		fmt.Println("Writer: Score updated")
		mu.Unlock()
	}()
	wg.Wait()
	fmt.Printf("Final score: %d\n", scores["Alice"])
}
