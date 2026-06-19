package main

import (
	"bufio"
	"hlebtest/questions"
	"hlebtest/startEnd"
	"os"
)

var Test bool

var Game bool

var zeroBread float64

var NameZeroBread string

var MixResult string

var mixBread string

var a string

var b string

var breads = map[string]float64{
	"Beliy":       0.0,
	"Cherniy":     0.0,
	"sSemechkami": 0.0,
	"Zasohshiy":   0.0,
	"Baget":       0.0,
	"StrangBread": 0.0, //выбирает нестандартные варианты
	"sChesnokom":  0.0,
	//	"mixBread":0.0 //равное кол-во у двух вариантов
	"idiotBread": 0.0, //проходить тест больше 10 минут
	"Testo":      0.0, //слишком маленький возраст
}

func main() {
	a = "♂️🍞:"
	b = "♀️🍞:"
	scanner := bufio.NewScanner(os.Stdin)

	startEnd.Start(Test, Game, scanner)
	questions.Q1(breads, scanner)
	questions.Q2(breads, scanner)
	questions.Q3(breads, scanner)
	questions.Q4(breads, scanner)
	questions.Q5(breads, scanner)
	startEnd.Conclusion(breads, zeroBread, MixResult, mixBread, NameZeroBread)
}
