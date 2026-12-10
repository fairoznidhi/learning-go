package main

import "fmt"

func main() {
	ch := make(chan int, 3)

	ch <- 10
	ch <- 20
	ch <- 30

	fmt.Println("Length:", len(ch))
	fmt.Println("Capacity:", cap(ch))

	value := <-ch
	ch <- 40

	fmt.Println("Received:", value)
	fmt.Println("Length:", len(ch))
	fmt.Println("Capacity:", cap(ch))
}
