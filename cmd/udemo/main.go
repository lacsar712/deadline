package main

import (
	"context"
	"fmt"
	"time"
	"example.com/deadline/internal/until"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	fmt.Println(until.WaitUntil(ctx))
}
