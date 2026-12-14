package main

import (
	"fmt"
	"sync"
	"time"
)

func double(n int) int {
	time.Sleep(2 * time.Second)
	fmt.Printf("Task %d completed\n", n)
	return n * 2
}

func produce(numbers []int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, n := range numbers {
			ch <- n
		}
	}()
	return ch
}

func processAndGather(in <-chan int, workerCount int) []int {
	out := make(chan int, workerCount)
	var wg sync.WaitGroup
	wg.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer wg.Done()
			for n := range in {
				fmt.Printf("Worker %d received %d\n", i, n)
				out <- double(n)
			}
		}()
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	var results []int
	for v := range out {
		results = append(results, v)
	}
	return results
}

func main() {
	const workerCount = 3
	numbers := []int{1, 2, 3, 4, 5, 6}

	in := produce(numbers)
	results := processAndGather(in, workerCount)
	fmt.Println(results)

	fmt.Println("All tasks completed")
}
