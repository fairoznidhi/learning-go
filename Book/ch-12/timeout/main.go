package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	//cancel()
	<-ctx.Done()
	fmt.Println(ctx.Err())
}
