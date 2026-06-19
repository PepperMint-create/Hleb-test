package startEnd

func FinalResult(breads map[string]float64, zeroBread float64, MixResult string, mixBread string, NameZeroBread string) string {
	zeroBread = -99.0
	MixResult = mixBread
	NameZeroBread = ""
	for key, value := range breads { //обычные варианты
		if zeroBread < value {
			zeroBread = value
			NameZeroBread = key
			// if zeroBread==value { // выходит 2 победителя
			// 	return MixResult
			// }
		}
		if zeroBread == -99.0 {
			NameZeroBread = "StrangBread" // что-то пошло не так/нет варианта больше zeroBread
			return NameZeroBread
		}

	}
	return NameZeroBread
}
