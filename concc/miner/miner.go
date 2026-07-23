package miner

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Miner(ctx context.Context, wg *sync.WaitGroup,transferPoint chan<- int, n int, power int) {
	defer wg.Done()
	for {
		// Этот шахтёр завершит своё выполнение СРАЗУ после сигнала о завершении рабочего дня
		fmt.Println("Я шахтёр номер:", n, "Начал добывать уголь!")

		select {
		case <-ctx.Done():
			fmt.Println("Я шахтёр номер:", n, "Мой рабочий день закончен!")
			return
		case <-time.After(1 * time.Second):
			fmt.Println("Я шахтёр номер:", n, "Добыл уголь:", power)
		}

		select {
		case <-ctx.Done():
			fmt.Println("Я шахтёр номер:", n, "Мой рабочий день закончен!")
			return
		case transferPoint <- power:
			fmt.Println("Я шахтёр номер:", n, "Передал уголь:", power)
		}
	
	}
}
	// for {
	// 	select {
	// 	case <- ctx.Done():
	// 		fmt.Println("Я шахетр номер",n, "Мой рб закончился")
	// 		return
	// 	default:
	// 		fmt.Println("Я шахтиер", n, "НАчал добывавть уголь")
	// 		time.Sleep(1 * time.Second)
	// 		fmt.Println("я шахетр номер",n , "Добыл уголь", power)

	// 		trasferPoint <- power
	// 		fmt.Println("Я шахтер номер",n,"передал уголь", power)
	// 	}
		
	// }

func MinerPool(ctx context.Context,minerCount int) <-chan int{
	coalTransferPoint := make(chan int) 

	wg := &sync.WaitGroup{}

	for i := 1; i <= minerCount; i++ {
		wg.Add(1)
		go Miner(ctx,wg, coalTransferPoint, i, i*10)
	}
	
	go func ()  {
		wg.Wait()
		close(coalTransferPoint)	
	}()

	return coalTransferPoint
}