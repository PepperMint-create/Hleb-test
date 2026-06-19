package main

import (
	"fmt"
)

func PlotEnd(a string, b string, Game bool, NameZeroBread string) {
	if Game == true {
		fmt.Println(a, "Теперь я готов признаться Хлеб-чан.Надеюсь наши виды хлеба совпадут.")
		fmt.Println(a, "Привет,Хлеб-чан.Ты не занята?")
		fmt.Println(b, "Нет.Что ты хотел?")
		fmt.Println(a, "Я прошёл тест и хочу сделать тебе предложение")
		if NameZeroBread == "Beliy" {
			fmt.Println(b, "Ого,ты такой же белый хлеб как и я.Это судьба, Хлеб-кун,я готова стать твоей девушкой.")
			fmt.Println("==Best end==")
		}
		if NameZeroBread == "Cherniy" {
			fmt.Print(b, "Но ведь ты чёрный хлеб,а я белый.Поверь мне,я была бы не против,но моя семья этого не одобрит. Прости меня,Хлеб-кун")
		}
		if NameZeroBread == "sSemechkami" {
			fmt.Print(b, "")

		}
		if NameZeroBread == "Zasohshiy" {
			fmt.Print(b, "О чём ты только думал,старый сухарь!")
			fmt.Print("Хлеб-чан с плачем убегает.Возможно ваша разница в возрасте и правда слишком большая.")
		}
		if NameZeroBread == "Baget" {
			fmt.Print("Не успев увидеть результаты теста Хлеб-чан краснеет и поднимает на Хлеб-куна глаза.")
			fmt.Print(b, "Хлеб-кун, я сама давно хотела тебе признаться.Ещё с того момента,как ты приехал в Хлебпонию из Хлебранции.")
			fmt.Println("Я хочу,чтобы ты стал моим парнем,Хлеб-кун.")
		}
		if NameZeroBread == "StrangBread" {
			fmt.Print(b, "Знаешь,ты очень странный хлеб,Хлеб-кун.Я подумаю над твоим предложением.")
			fmt.Print("На следующий день Хлеб-кун узнал,что Хлеб-чан перевелась в частную особоохраняемую школу.")
		}
		if NameZeroBread == "sChesnokom" {
			fmt.Print(b, " ")

		}
		if NameZeroBread == "mixBread" {
			fmt.Print(b, "Ты мне тоже нравишся,Хлеб-кун.Ты такая многогранная личность!")

		}
		if NameZeroBread == "idiotBread" {
			fmt.Print("Хлеб-учительница будит Хлеб-куна,уснувшего над тестом.Возможно сначала нужно наладить режим,а только потом идти признаваться Хлеб-чан.")

		}
		if NameZeroBread == "Testo" {
			fmt.Print(b, " ")

		}

	}
}
