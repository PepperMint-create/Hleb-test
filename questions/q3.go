package questions

import (
	"bufio"
	"fmt"
	"strconv"
)

func Q3(breads map[string]float64, scanner *bufio.Scanner) {
	var Years int

	fmt.Println("Сколько вам лет?")
	fmt.Print("Ответ:")
	if scanner.Scan() {
		text := scanner.Text()
		Years, _ = strconv.Atoi(text)
	}
	if Years <= 10 {
		breads["Testo"] += 6
		breads["Beliy"] += 2
		breads["Zasohshiy"] -= 1.5
	}
	if Years > 10 && Years < 18 {
		breads["Zasohshiy"] -= 0.5
		breads["Cherniy"] += 0.5
		breads["Beliy"] += 1.0
	}
	if Years > 18 && Years < 27 {
		breads["Zasohshiy"] += 1.0
		breads["Cherniy"] += 1.0
		breads["Beliy"] += 0.5
	}
	if Years > 27 && Years < 45 {
		breads["Zasohshiy"] += 2.5
		breads["Cherniy"] += 1.0
	}
	if Years > 45 && Years < 99 {
		breads["Zasohshiy"] += 15
		breads["Cherniy"] += 6.0
	} else {
		breads["StrangBread"] += 2.0
		breads["Zasohshiy"] += 12.0
	}
	fmt.Println(" ")
}
