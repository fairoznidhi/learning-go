package main

import (
	"fmt"
	"runtime"
)

func countTo(max int) <-chan int {
	ch := make(chan int)
	go func() {
		for i := 0; i < max; i++ {
			ch <- i
		}
		close(ch)
	}()
	return ch
}

func main() {
	fmt.Println("Before:", runtime.NumGoroutine())
	ch := countTo(10)
	for i := range ch {
		if i > 5 {
			break
		}
		fmt.Println(i)
	}
	fmt.Println("After:", runtime.NumGoroutine())

	value, ok := <-ch
	fmt.Println(value, ok)
}
