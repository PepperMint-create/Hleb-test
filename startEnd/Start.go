package startEnd

import (
	"bufio"
	"errors"
	"fmt"
	"time"
)

func Start(Test bool, Game bool, scanner *bufio.Scanner) error {
	Test = false
	Game = false
	fmt.Println("Выберите режим:")
	fmt.Println("а)Тест")                   // результат не влияет на режим Игра
	fmt.Println("б)Проходить с концовками") //в конце будет показано, сколько концовой найдено
	var tipeGame string
	if scanner.Scan() {
		tipeGame = scanner.Text()
	}
	if tipeGame == "а" {
		time.Sleep(2 * time.Second)
		Test = true
		fmt.Println("Сейчас вы пройдёте тест на то,какой вы хлеб. Будьте максимально честны перед собой и как следует повеселитесь.")
		fmt.Println(" ")
		time.Sleep(1 * time.Second)
		return nil
	}
	if tipeGame == "б" {
		Game = true
		fmt.Print("проверка")
		fmt.Println("Сейчас вы пройдёте тест на то,какой вы хлеб. Будьте максимально честны перед собой и как следует повеселитесь.")
		time.Sleep(2 * time.Second)
		return nil
	} else {
		return errors.New("Некорректный выбор")
	}
}
