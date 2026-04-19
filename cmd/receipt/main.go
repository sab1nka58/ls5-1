package main

import (
	"fmt"
	"ls5/internal/commission"
)

func main() {
	var sum int
	var cardType int
	var comm int

	fmt.Print("Введите сумму:")
	fmt.Scan(&sum)

	for {
		if sum >= 500 || sum <= 15000000 {
			break
		}
		fmt.Println(" Неверная сумма! Минимум 500, максимум 15000000")
	}

	fmt.Print("Alif карта? (1-да/0-нет):")
	fmt.Scan(&cardType)
	if cardType == 0 {
		comm = commission.OtherCard(sum)
	} else {
		comm = commission.AlifCard(sum)
	}
	total := sum + comm

	fmt.Println("\n======== Чек ========")
	fmt.Printf("Сумма: %d сум\n", sum)
	fmt.Printf("Комиссия: %d сум\n", comm)
	fmt.Printf("Итого: %d сум\n", total)
	fmt.Println("Статус: Исполнено")
	fmt.Println("=====================")

}
