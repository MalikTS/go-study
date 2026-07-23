package main

import (
	"fmt"
	"strconv"
	"time"
)


func main() {
	intCh := make(chan int)
	strCh := make(chan string)

	go func() {
		i := 1
		for {
			intCh <- i
			i++
			time.Sleep(5000 * time.Millisecond)			
		}
	}()


	go func () {
		i := 1
		for {
			strCh <- "hi" + strconv.Itoa(i)
			i++
			time.Sleep(1000 * time.Millisecond)
		}
	}()

	for {
		select {
		case number := <- intCh:
			fmt.Println(number)
		case str := <- strCh:
			fmt.Println(str)
		}
	
	}
}



// type Product struct {
// 	Name string
// 	Cost int
// }

// type Wallet struct {
// 	Balance int    // тут я имею ввиду сколько денег, ну ниче умнее, чем size я не придума
// 	Type    string // карта либо же наличка type - тип валюты в кошельке
// }

// type Cart struct {
// 	Items []Product // срез товаров
// }

// func CalculateTotal(items []Product) int {
// 	cost := 0 // переменная для накопления суммы
// 	for _, item := range items {
// 		cost += item.Cost
// 	}
// 	return cost
// }

// func CheckBalance(total int, balance int) bool {
// 	if total > balance{
// 		return false
// 	} 
// 	return true
// }

// func main() {
// 	product := []Product{
// 		{Name: "Огурцы", Cost: 400},
// 		{Name: "Помидоры", Cost: 500},
// 		{Name: "Лук", Cost: 100},
// 		{Name: "Картошка", Cost: 200},
// 	}

// 	wallet := Wallet{
// 		Balance: 1000,
// 		Type:    "Наличка",
// 	}

// 	cart := Cart{}

// 	cart.Items = append(cart.Items, product[0])
// 	cart.Items = append(cart.Items, product[1])

// 	total := CalculateTotal(cart.Items)
// 	fmt.Println("общая стоимость:", total)

// 	check := CheckBalance(total, wallet.Balance)
// 		if check {
// 			fmt.Println("Приятной покупки")
// 		} else {
// 			fmt.Println("Недостаточно средств")
// 		}

// }