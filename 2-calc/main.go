package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Калькулятор")
	numbers := []float64{}
	operation := scanUserOperation()
	for {
		scan := scanUserNumbers()
		if scan == 0 {
			break
		}
		numbers = append(numbers, scan)
	}
	switch {
	case operation == "SUM" || operation == "sum":
		sum := calculateSum(numbers)
		fmt.Printf("Сумма чисел: %.2f,", sum)
	case operation == "AVG" || operation == "avg":
		avg := calculateAvg(numbers)
		fmt.Printf("Среднее значение чисел: %.2f,", avg)
	case operation == "MED" || operation == "med":
		med := calculatedMed(numbers)
		fmt.Printf("Медиана чисел: %.2f,", med)
	}
}

func scanUserOperation() string {
	var scan string
	for {
		fmt.Println("AVG - среднее, SUM - сумма, MED - медиана:")
		fmt.Scan(&scan)
		if scan != "AVG" && scan != "SUM" && scan != "MED" && scan != "avg" && scan != "sum" && scan != "med" {
			fmt.Println("Введена неверная операция")
			continue
		}
		break
	}
	return scan
}

func scanUserNumbers() float64 {
	var num float64
	fmt.Print("Введите числа (n для выхода):")
	fmt.Scan(&num)
	return num
}

func calculateSum(numbers []float64) float64 {
	balance := 0.0
	for _, value := range numbers {
		balance += value
	}
	return balance
}

func calculateAvg(numbers []float64) float64 {
	balance := 0.0
	for _, value := range numbers {
		balance += value
	}
	avg := float64(balance) / float64(len(numbers))
	return avg
}

func calculatedMed(numbers []float64) float64 {
	sorted := make([]float64, len(numbers))
	copy(sorted, numbers)
	sort.Float64s(sorted)
	n := len(sorted)
	if n%2 == 0 {
		return (sorted[n/2-1] + sorted[n/2]) / 2
	}
	return sorted[n/2]
}
