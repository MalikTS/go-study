package main

// import (
// 	"fmt"
// 	"time"
// )

// func mine(transferPoint chan int, n int) {
// 	fmt.Println("ПОХОД В шахту номер", n, "начался")
// 	time.Sleep(1 * time.Second)
// 	fmt.Println("ПОХОД В шахту номер", n, "закончился")

// 	transferPoint <- 10
// }

// func main() {
// 	coal := 0

// 	transferPoint := make(chan int, 3)

// 	initTime := time.Now()

// 	go mine(transferPoint, 1)
// 	go mine(transferPoint, 2)
// 	go mine(transferPoint, 3)

// 	coal += <-transferPoint
// 	time.Sleep(1* time.Second)
// 	coal += <-transferPoint
// 	time.Sleep(1* time.Second)
// 	coal += <-transferPoint
// 	time.Sleep(1* time.Second)

// 	fmt.Println("Добыли", coal, "Угля")
// 	fmt.Println(time.Since(initTime))

// }
