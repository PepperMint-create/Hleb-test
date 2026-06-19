package questions

import (
	"bufio"
	"fmt"
)

func Q2(breads map[string]float64, scanner *bufio.Scanner) {
	var Emo string
	fmt.Println("Как вы себя ощущаете? (Выберите букву-вариант)")
	fmt.Println("А)🥰")
	fmt.Println("Б)😄")
	fmt.Println("В)😐")
	fmt.Println("Г)😢")
	fmt.Println("Д)😭")
	fmt.Print("Ответ:")
	if scanner.Scan() {
		Emo = scanner.Text()
	}
	if Emo == "А" || Emo == "а" {
		breads["Beliy"] += 2.0
		breads["sChesnokom"] += 1.0
		breads["Zasohshiy"] -= 1.0
		breads["sSemechkami"] += 1.5
	}
	if Emo == "Б" || Emo == "б" {
		breads["Beliy"] += 1.0
		breads["sChesnokom"] += 0.5
		breads["Zasohshiy"] -= 0.5
		breads["sSemechkami"] += 0.5
	}
	if Emo == "В" || Emo == "в" {
		breads["Beliy"] += 1.0
		breads["sChesnokom"] += 0.5
		breads["Zasohshiy"] -= 0.5
	}
	if Emo == "Г" || Emo == "г" {
		breads["Beliy"] -= 1.0
		breads["sChesnokom"] += 0.5
		breads["Zasohshiy"] -= 0.5
	}
	if Emo == "Д" || Emo == "д" {
		breads["Beliy"] -= 2.5
		breads["sChesnokom"] += 2.5
		breads["Zasohshiy"] -= 0.5
	} else {
		breads["StrangBread"] += 2.0
	}
	fmt.Println(" ")
}
