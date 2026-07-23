package main

import (
	"fmt"

	"go-2part/payments"
	"go-2part/payments/methods"

)

func main() {
	method := methods.NewCrypto()

	paymentsModule := payments.NewPaymentModule(method)

	paymentsModule.Pay("Бургер", 5)
	paymentsModule.Pay("Телефон", 30)
	paymentsModule.Pay("Игра", 10)

	allInfo := paymentsModule.AllInfo()

	fmt.Println(allInfo)
}
