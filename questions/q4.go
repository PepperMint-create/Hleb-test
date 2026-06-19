package questions

import (
	"bufio"
	"fmt"
	"strings"
)

func Q4(breads map[string]float64, scanner *bufio.Scanner) {
	var Temper string
	fmt.Println("Выберите свой темперамент: ")
	fmt.Println("•Холерик")
	fmt.Println("•Флегматик")
	fmt.Println("•Меланхолик")
	fmt.Println("•Сангвиник")
	fmt.Println("•Не знаю/Смешанный.")
	fmt.Print("Ответ:")
	if scanner.Scan() {
		Temper = scanner.Text()
	}
	strings.ToLower(Temper)
	if Temper == "холерик" {
		breads["Baget"] += 1.0
		breads["Cherniy"] += 2.0
		breads["sChesnokom"] += 3.0
	}

	if Temper == "флегматик" {
		breads["Zasohshiy"] += 2.5
		breads["Cherniy"] += 2.0
		breads["sSemechkami"] += 1.5
	}

	if Temper == "меланхолик" {
		breads["Baget"] += 3.0
		breads["sSemechkami"] += 4.0
		breads["Testo"] += 2
	}

	if Temper == "сангвиник" {
		breads["Beliy"] += 4.0
		breads["sSemechkami"] += 2.0
	}

	if Temper == "не знаю" || Temper == "смешанный" {
		breads["StrangBread"] += 2.0
	} else {
		breads["StrangBread"] += 4.5
	}
	fmt.Println(" ")
}
