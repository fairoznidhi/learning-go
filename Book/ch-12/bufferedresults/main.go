package main

import "fmt"

func main() {
	numbers := []int{10, 20, 30}
	ch := make(chan int, len(numbers))

	for _, number := range numbers {
		go func() {
			ch <- number * 2
		}()
	}

	for range numbers {
		fmt.Println(<-ch)
	}
}
