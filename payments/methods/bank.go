package methods

import (
	"fmt"
	"math/rand"

)

type Bank struct{}

func NewBank() Bank{
	return Bank{}  
}

func (b Bank) Pay(usd int) int {
	fmt.Println("ОПлата банком")
	fmt.Println("Размер оплаты:", usd, "USDT")

	return rand.Int()

}


func (b Bank) Cancel(id int) {
	fmt.Println("Отмена операции", id)
}
