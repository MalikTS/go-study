package main

import (
	"context"
	"fmt"
	"time"
)

func Foo(ctx context.Context, n int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Foo завершилась :(", n)
			return
		default:
			fmt.Println("Foo продолжает своё выполнение!", n)
		}

		time.Sleep(100 * time.Millisecond)
	}
}

func Boo(ctx context.Context, n int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Boo завершилась :(", n)
			return
		default:
			fmt.Println("Boo продолжает своё выполнение!", n)
		}

		time.Sleep(100 * time.Millisecond)
	}
}

func main() {

	parentContext, parentCancel := context.WithCancel(context.Background())

	childContext, childCancel := context.WithCancel(parentContext)


	go Foo(parentContext, 1)
	go Foo(parentContext, 2)
	go Foo(parentContext, 3)


	go Boo(childContext, 1)
	go Boo(childContext, 2)
	go Boo(childContext, 3)


	time.Sleep(2 * time.Second)
	childCancel()

	time.Sleep(2 * time.Second)
	parentCancel()

	time.Sleep(1 * time.Second)
	fmt.Println("main завершился!")
}