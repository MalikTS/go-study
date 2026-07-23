package methods

import (
	"fmt"
	"math/rand"

)

type Crypto struct{}

func NewCrypto() Crypto{
	return Crypto{}  
}

func (c Crypto) Pay(usd int) int {
	fmt.Println("ОПлата криптой")
	fmt.Println("Размер оплаты:", usd, "USDT")

	return rand.Int()

}


func (c Crypto) Cancel(id int) {
	fmt.Println("Отмена криптооперации", id)
}
