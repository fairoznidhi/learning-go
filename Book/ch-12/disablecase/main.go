package main

import "fmt"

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

func main() {
	ch1 := produce([]int{10, 20, 30})
	ch2 := produce([]int{100, 200, 300, 400, 500})

	for count := 0; count < 2; {
		select {
		case v, ok := <-ch1:
			if !ok {
				ch1 = nil
				count++
				continue
			}
			fmt.Printf("Channel1: %d \n", v)

		case v, ok := <-ch2:
			if !ok {
				ch2 = nil
				count++
				continue
			}
			fmt.Printf("Channel2: %d \n", v)
		}
	}
}
