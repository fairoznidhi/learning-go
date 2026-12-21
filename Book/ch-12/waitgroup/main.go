package main

import (
	"fmt"
	"sync"
	"time"
)

func task(id int) {
	time.Sleep(2 * time.Second)
	fmt.Printf("Task %d completed\n", id)
}

func main() {
	var wg sync.WaitGroup
	const taskCount = 3
	wg.Add(taskCount)
	for i := 0; i < taskCount; i++ {
		go func() {
			defer wg.Done()
			task(i)
		}()
	}
	wg.Wait()
	fmt.Println("All tasks completed")
}
