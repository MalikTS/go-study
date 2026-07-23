package error

import (
	"fmt"
	"math/rand"

)

type User struct {
	Name     string
	Ballance int
}

type Car struct {
	Armor int
}

func (c *Car) Gas() int {
	kmch := rand.Intn(150)

	c.Armor -= 10

	return kmch
}

func main() {
	defer func() {
		p := recover()
		if p != nil {
			fmt.Println("Была паника", p)
		}
	}()
	slice := []int{1, 2, 3}
	fmt.Println(slice[4])

	car := Car{
		Armor: 25,
	}

	fmt.Println(car)
	kmch := car.Gas()
	fmt.Println(kmch)

	fmt.Println(car)
}
