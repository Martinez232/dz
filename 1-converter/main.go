package main

import (
	"errors"
	"fmt"
)

func main() {
	for {
		val, result := valInput()
		quantity := quantityInput()
		final, err := calculated(val, result, quantity)
		if err != nil {
			fmt.Println(err)
			continue
		}
		outputResult(final)
		isRepeatCalculation := checkRepeatCalculation()
		if !isRepeatCalculation {
			break
		}
	}
}

func valInput() (string, string) {
	var val, result string
	var a string = "USD"
	var b string = "EUR"
	var c string = "RUB"
	g := fmt.Sprintf("Введите свою валюту(%s, %s, %s):", a, b, c)
	fmt.Print(g)
	fmt.Scan(&val)
	switch {
	case val == a:
		q := fmt.Sprintf("Введите валюту, которую хотите получить(%s, %s): ", b, c)
		fmt.Print(q)
		fmt.Scan(&result)
	case val == b:
		w := fmt.Sprintf("Введите валюту, которую хотите получить(%s, %s): ", a, c)
		fmt.Print(w)
		fmt.Scan(&result)
	case val == c:
		e := fmt.Sprintf("Введите валюту, которую хотите получить(%s, %s): ", a, b)
		fmt.Print(e)
		fmt.Scan(&result)
	}
	return val, result
}

func quantityInput() float64 {
	var quantity float64
	fmt.Print("Введите количество вашей валюты: ")
	fmt.Scan(&quantity)
	return quantity
}

func calculated(val string, result string, quantity float64) (float64, error) {
	if val != "USD" && val != "EUR" && val != "RUB" && result != "USD" &&
		result != "EUR" && result != "RUB" && quantity <= 0 {
		return 0, errors.New("Указана неверная валюта")
	}
	var QWE float64
	const USDEUR float64 = 0.85
	const USDRUB float64 = 76.65
	const EURRUB float64 = 90.15
	switch {
	case val == "USD" && result == "EUR":
		QWE = quantity * USDEUR
	case val == "USD" && result == "RUB":
		QWE = quantity * USDRUB
	case val == "EUR" && result == "RUB":
		QWE = quantity * EURRUB
	case val == "EUR" && result == "USD":
		QWE = quantity / USDEUR
	case val == "RUB" && result == "USD":
		QWE = quantity / USDRUB
	case val == "RUB" && result == "EUR":
		QWE = quantity / EURRUB
	}
	return QWE, nil
}

func outputResult(final float64) {
	result := fmt.Sprintf("Ваша сконвертируемая валюта: %.2f", final)
	fmt.Println(result)
}

func checkRepeatCalculation() bool {
	var userChoise string
	fmt.Print("Вы хотите сделать ещё расчёт (y/n): ")
	fmt.Scan(&userChoise)
	if userChoise == "y" || userChoise == "Y" {
		return true
	}
	return false
}
