package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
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
	for {
		g := fmt.Sprintf("Введите свою валюту(%s, %s, %s):", a, b, c)
		fmt.Print(g)
		fmt.Scan(&val)
		if val != a && val != b && val != c {
			fmt.Println("Введена неверная валюта")
			continue
		}
		break
	}
	switch {
	case val == a:
		for {
			q := fmt.Sprintf("Введите валюту, которую хотите получить(%s, %s): ", b, c)
			fmt.Print(q)
			fmt.Scan(&result)
			if result != b && result != c {
				fmt.Println("Введена неверная валюта")
				continue
			}
			break
		}
	case val == b:
		for {
			w := fmt.Sprintf("Введите валюту, которую хотите получить(%s, %s): ", a, c)
			fmt.Print(w)
			fmt.Scan(&result)
			if result != a && result != c {
				fmt.Println("Введена неверная валюта")
				continue
			}
			break
		}
	case val == c:
		for {
			e := fmt.Sprintf("Введите валюту, которую хотите получить(%s, %s): ", a, b)
			fmt.Print(e)
			fmt.Scan(&result)
			if result != a && result != b {
				fmt.Println("Введена неверная валюта")
				continue
			}
			break
		}
	}
	return val, result
}

func quantityInput() float64 {
	fmt.Scanln()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Введите количество вашей валюты: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		quantity, err := strconv.ParseFloat(input, 64)
		if err != nil {
			fmt.Println("Ошибка: Введите число")
			continue
		}
		if quantity <= 0 {
			fmt.Println("Введено неверное количество валюты")
			continue
		}
		return quantity
	}
}

func calculated(val string, result string, quantity float64) (float64, error) {
	if val != "USD" && val != "EUR" && val != "RUB" && result != "USD" &&
		result != "EUR" && result != "RUB" && quantity <= 0 {
		return 0, errors.New("Указана неверная валюта")
	}
	var QWE float64
	const USDEUR float64 = 0.85
	const USDRUB float64 = 76.65
	const EURRUB float64 = USDRUB / USDEUR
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

func checkRepeatCalculation() bool {
	var userChoise string
	fmt.Print("Вы хотите сделать ещё расчёт (y/n): ")
	fmt.Scan(&userChoise)
	if userChoise == "y" || userChoise == "Y" {
		return true
	}
	return false
}

func outputResult(final float64) {
	result := fmt.Sprintf("Ваша сконвертируемая валюта: %.2f", final)
	fmt.Println(result)
}
