package main

import (
	"fmt"
	"sync"
	"time"
)

var once sync.Once

func initialize() {
	time.Sleep(2 * time.Second)
	fmt.Println("Initialization completed")
}

func main() {
	var wg sync.WaitGroup
	const workerCount = 3
	wg.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer wg.Done()
			fmt.Printf("Worker %d started\n", i+1)
			once.Do(initialize)
			fmt.Printf("Worker %d completed\n", i+1)
		}()
	}
	wg.Wait()
	fmt.Println("All workers completed")
}
