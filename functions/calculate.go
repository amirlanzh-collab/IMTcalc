package functions

import (
	"fmt"
	"math"
	"os"
)

func NewCalculation() {
	fmt.Println("___Калькулятор ИМТ___")
	height, weight := GetUserInput()
	imt := CalculateIMT(height, weight)
	OutputResult(imt)

	switch {
	case imt < 18.5:
		fmt.Println("Масса недостаточная")
	case imt >= 18.5 && imt < 25:
		fmt.Println("Нормальная масса")
	case imt >= 25 && imt < 30:
		fmt.Println("Избыточный вес")
	case imt >= 30 && imt < 35:
		fmt.Println("1-ая стадия ожирения")
	case imt >= 35 && imt < 40:
		fmt.Println("2-ая стадия ожирения")
	case imt > 40:
		fmt.Println("Вы мама Гослинга...")
	}
	var save string
	fmt.Println()
	fmt.Println("Желаете сохранить результат?\n 1)да \n 2)нет")
	fmt.Scan(&save)
	if save == "да" {
		var date string
		fmt.Println("Введите дату(например: 22.05.2007):")
		fmt.Scan(&date)

		record := fmt.Sprintf("Дата: %s, Рост: %.1f, Вес: %.1f, ИМТ: %.1f\n", date, height, weight, imt)

		f, err := os.OpenFile("result.txt", os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			fmt.Println("Ошибка при открытии файла", err)
			return
		}
		defer f.Close()

		_, err = f.WriteString(record)
		if err != nil {
			fmt.Println("Ошибка при записи:", err)
			return
		} else {
			fmt.Println("Данные успешно сохранены!")
		}
	}
}

func OutputResult(imt float64) {
	result := fmt.Sprintf("Ваш IMT: %.1f\n", imt)
	fmt.Print(result)
}

func CalculateIMT(height float64, weight float64) float64 {
	imt := weight / math.Pow(height/100, 2)
	return imt
}

func GetUserInput() (float64, float64) {
	var height float64
	var weight float64

	fmt.Print("Введите свой рост: ")
	fmt.Scan(&height)

	fmt.Print("Введите свой вес: ")
	fmt.Scan(&weight)

	return height, weight
}
