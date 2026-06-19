package questions

import (
	"bufio"
	"fmt"
	"strings"
)

func Q5(breads map[string]float64, scanner *bufio.Scanner) {
	var week string
	fmt.Println("И последний вопрос!Какой ваш любимый день недели?")
	fmt.Print("Ответ:")
	if scanner.Scan() {
		week = scanner.Text()
	}

	strings.ToLower(week)
	if week == "понедельник" {
		breads["Zasohshiy"] += 2.0
		breads["Beliy"] += 1.5
	}
	if week == "вторник" {
		breads["Baget"] += 3.0
		breads["sChesnokom"] += 2.4
	}
	if week == "среда" {
		breads["sSemechkami"] += 3.4
	}
	if week == "четверг" {
		breads["sChesnokom"] += 2.5
	}
	if week == "пятница" {
		breads["Cherniy"] += 4.0
		breads["Testo"] += 3.0
	}
	if week == "суббота" {
		breads["sSemechkami"] += 1.7
		breads["Baget"] += 2.7
	}
	if week == "воскресенье" {
		breads["sSemechkami"] += 3.0
		breads["Cherniy"] += 2.5
	} else {
		breads["StrangBread"] += 5.0
		breads["idiotBread"] += 11.0
	}
	fmt.Println(" ")
}
