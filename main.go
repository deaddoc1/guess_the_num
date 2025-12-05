package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	var num int64

	rand.Seed(time.Now().UnixNano())
	secret := rand.Intn(10) + 1

	fmt.Println("Я загадал число...")
	fmt.Print("(введите число от 1 до 10): ")

	for {
		fmt.Scan(&num)

		if num < int64(secret) {
			fmt.Println("Мое число больше!")
			fmt.Print("(введите число от 1 до 10): ")
		} else if num > int64(secret) {
			fmt.Println("Мое число меньше!")
			fmt.Print("(введите число от 1 до 10): ")
		} else {
			fmt.Println("Вы ввели: ", num)
			fmt.Println("Я загадал: ", secret)
			fmt.Println("Ты угадал!")
			break
		}
	}
}
