package main

import (
	"fmt"
	"time"
)

func PlotStart(a string, b string, Game bool) {
	if Game == true {
		fmt.Println(a, "Меня зовут Хлеб-кун.")
		time.Sleep(5 * time.Second)
		fmt.Println(a, "Я живу в городе Хлебокио и чувствую себя самым несчастным хлебом на планете, ведь не могу признаться в любви моей однокласнице,Хлеб-чан.")
		time.Sleep(5 * time.Second)
		fmt.Println(a, "В нашем мире чтобы сочетаться браком нужно пройти тест на вид хлеба,а я его ещё не проходил.")
		time.Sleep(5 * time.Second)
		fmt.Println(a, "Вчера я договорился со своей учительницей и она принесла мне тест.Когда я узнаю результат, то сразу признаюсь Хлеб-чан несмотря на результат!")
		time.Sleep(5 * time.Second)
	}
}
