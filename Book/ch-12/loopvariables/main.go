package main

import "fmt"

func main() {
	urls := []string{
		"https://example.com/about",
		"https://example.com/blog",
		"https://example.com/contact",
	}
	done := make(chan struct{})
	// Closure capture
	for _, url := range urls {
		go func() {
			fmt.Println(url)
			done <- struct{}{}
		}()
	}
	for range len(urls) {
		<-done
	}

	// Explicit Parameter passing
	for _, url := range urls {
		go func(u string) {
			fmt.Println(u)
			done <- struct{}{}
		}(url)
	}
	for range len(urls) {
		<-done
	}

	fmt.Println("All goroutines completed")
}
