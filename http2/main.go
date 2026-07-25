package main

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"
)
var mtx = sync.Mutex{}
var money = 1000
var bank = 0

func payHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil{
		w.WriteHeader(http.StatusInternalServerError)

		msg := "fail to read HTTP body" + err.Error()
		fmt.Println(msg)
		_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to read HTTP response", err)
		}
		return
	}

	httpRequestBodyString := string(httpRequestBody)


	paymentAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		msg := "fail to convert HTTP body to int:" + err.Error()
		fmt.Println(msg)
		_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to read HTTP response", err)
		}
		return
	}

	mtx.Lock()
	if money - paymentAmount >= 0 { 
	money -= paymentAmount	
	msg := "Оплата прошла успешно:" + strconv.Itoa(money) 
	fmt.Println(msg)
	_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to read HTTP response", err)
		}
	} 
	mtx.Unlock()
}

func saveHandler(w http.ResponseWriter, r *http.Request) {
	httpRequestBody, err := io.ReadAll(r.Body)
	if err != nil{
		w.WriteHeader(http.StatusBadRequest)

		msg := "fail to read HTTP request body" + err.Error()
		fmt.Println(msg)
		_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to read HTTP response")
		}
		return
	}


	httpRequestBodyString := string(httpRequestBody)


	saveAmount, err := strconv.Atoi(httpRequestBodyString)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)

		msg := "fail to convert HTTP body to int:" + err.Error()
		fmt.Println(msg)
		_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to read HTTP response")
		}
		return
	}

	mtx.Lock()
	if money>=saveAmount {
		money-=saveAmount
		bank+=saveAmount
		msg := "Успешно. Money: " + strconv.Itoa(money) + ", Bank: " + strconv.Itoa(bank)
		msgMoney := "Новое значение переменной money:" + strconv.Itoa(money)
		fmt.Println(msgMoney)
		msgBank := "Новое значение переменной bank:" + strconv.Itoa(bank)
		fmt.Println(msgBank)
		_, err := w.Write([]byte(msg))
		if err != nil {
			fmt.Println("fail to read HTTP response")
		}
	}
	mtx.Unlock()
}

func main() {
	http.HandleFunc("/pay", payHandler)
	http.HandleFunc("/save", saveHandler)

	err := http.ListenAndServe(":9091", nil)
	if err != nil {
		fmt.Println("HTTP server error", err)
	}
}