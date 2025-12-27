package functions

import (
	"fmt"
	"os"
)

func ViewHistory() {
	f, err := os.ReadFile("C:/Users/User/Documents/go-demo/result.txt")
	if err != nil {
		fmt.Println("Ошибка при открытия файла:", err)
		return
	}
	history := string(f)
	fmt.Println("Ваша история:")
	fmt.Println(history)
}

func ClearHistory() {
	var cleanChoise string
	fmt.Println("Вы точно хотите удалить данные?\n1)да\n2)нет")
	fmt.Scan(&cleanChoise)
	if cleanChoise == "да" {
		err := os.Truncate("C:/Users/User/Documents/go-demo/result.txt", 0)
		if err != nil {
			fmt.Println("Ошибка при оичстке истории:", err)
			return
		}
		fmt.Println("История очищена")
	}

}
