package questions

import (
	"bufio"
	"fmt"
	"strings"
)

func Q1(breads map[string]float64, scanner *bufio.Scanner) {
	var EyColl string
	fmt.Println("Какого цвета у вас глаза?")
	fmt.Print("Ответ:")
	if scanner.Scan() {
		EyColl = scanner.Text()
	}
	strings.ToLower(EyColl)
	if EyColl == "голубые" {
		breads["Beliy"] += 1.0
		breads["Cherniy"] += 1.0
	}
	if EyColl == "зелёные" || EyColl == "зеленые" {
		breads["Baget"] += 1.0
		breads["sChesnokom"] += 1.0
	}
	if EyColl == "карие" {
		breads["sSemechkami"] += 1.0
		breads["sChesnokom"] += 1.0
	}
	if EyColl == "серые" {
		breads["Zasohshiy"] += 1.0
		breads["Cherniy"] += 1.0
	} else {
		breads["StrangBread"] += 1.5
	}
	fmt.Println(" ")

}
