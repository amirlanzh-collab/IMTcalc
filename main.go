package main

import (
	"fmt"
	"os"

	"github.com/amirlanzh-collab/IMTcalc/functions"
)

func main() {
	for {
		fmt.Println("___КАЛЬКУЛЯТОР ИМТ___")
		fmt.Println("---МЕНЮ---")
		fmt.Println("1)Новый расчет")
		fmt.Println("2)Просмотр истории")
		fmt.Println("3)Очистить историю")
		fmt.Println("4)Выход")

		var choice int
		fmt.Println("Ваш выбор:")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			functions.NewCalculation()
		case 2:
			functions.ViewHistory()
		case 3:
			functions.ClearHistory()
		case 4:
			fmt.Println("Выход...")
			os.Exit(0)
		}
	}
}
