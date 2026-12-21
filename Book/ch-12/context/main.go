package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	cancel()
	<-ctx.Done()
	fmt.Println("Cancellation received")
}
