package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	var num int64

	rand.Seed(time.Now().UnixNano())

	for {

		var try int64
		secret := rand.Intn(10) + 1

		fmt.Println("Я загадал число...")
		fmt.Print("(введите число от 1 до 10): ")

		for {

			for {
				_, err := fmt.Scan(&num)
				if err != nil {
					fmt.Println("Введите ЧИСЛО.")
					fmt.Print("(Введите число от 1 до 10):")

					var trash string
					fmt.Scan(&trash)
					continue
				}
				break
			}

			try++

			if num < int64(secret) {
				fmt.Println("Мое число больше!")
				fmt.Print("(введите число от 1 до 10): ")
			} else if num > int64(secret) {
				fmt.Println("Мое число меньше!")
				fmt.Print("(введите число от 1 до 10): ")
			} else {
				fmt.Println("Вы ввели: ", num)
				fmt.Println("Я загадал: ", secret)
				fmt.Println("Ты угадал! Тебе понадобилось", try, "попыток!")
				break
			}
		}

		var answer string

		fmt.Print("Сыграем еще?: (y/n)")
		fmt.Scan(&answer)

		if answer != "y" && answer != "Y" {
			fmt.Println("Спасибо за игру, пока!")
			break
		}

		fmt.Println("------------------------------")

	}
}
