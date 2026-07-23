package postman

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func Postman(ctx context.Context, wg *sync.WaitGroup,trasferPoint chan<- string, n int, mail string) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Я почтальон ", n, "Мой рб закончен")
			return 
		default:
			fmt.Println("я почтальн номер", n, "Взял письмо")
			time.Sleep(1 * time.Second)
			fmt.Println("Я почтальон номер", n, "Письмо донес", mail)

			trasferPoint <- mail

			fmt.Println("я почиатльон номер", n ," передал письмо", mail)
		}
		
	}
}

func PostmanPool(ctx context.Context, postmanCount int) <-chan string {
	mailTransferPoint := make(chan string)
	wg := &sync.WaitGroup{}
	
	for i := 1; i <= postmanCount; i++ {
		wg.Add(1)
		go Postman(ctx, wg, mailTransferPoint,i, postmanToMail(i))
	}

	go func ()  {
		wg.Wait()
		close(mailTransferPoint)	
	}()
	return mailTransferPoint
}

func postmanToMail(postmanNumber int) string {
	ptm := map[int] string {
		1: "Семеынй привет",
		2: "Приглашение отдруга",
		3: "инфа из автосервиса",
	}

	mail,ok := ptm[postmanNumber]
	if !ok {
		return "лотерея"
	}
	return  mail
}