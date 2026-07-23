package methods

import (
	"fmt"
	"math/rand"

)

type PayPal struct{}

func NewPayPal() PayPal{
	return PayPal{}  
}

func (p PayPal) Pay(usd int) int {
	fmt.Println("ОПлата пайпалом")
	fmt.Println("Размер оплаты:", usd, "USDT")

	return rand.Int()

}


func (p PayPal) Cancel(id int) {
	fmt.Println("Отмена операции", id)
}
