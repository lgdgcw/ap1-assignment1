package main

import (
	"fmt"
	"strings"
	"time"
)

const CalWidth = 21

// PrintCalendar печатает календарь месяца и неделя начинается с понедельника.
// Если mark не 0, то этот день печатается со звёздочкой перед числом.
func PrintCalendar(year int, month time.Month, mark int) {
	title := fmt.Sprintf("%s %d", month, year)
	spaces := (CalWidth - len(title)) / 2
	fmt.Println(strings.Repeat(" ", spaces) + title)

	fmt.Println(" Mo Tu We Th Fr Sa Su")

	// первое число месяца
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)

	// Воскресенье как ноль = 0, а нам нужно чтобы понедельник был 0
	// поэтому сдвигаем по формуле (weekday + 6) % 7
	start := (int(first.Weekday()) + 6) % 7

	// день 0 следующего месяца = последний день этого месяца
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	days := last.Day()

	// пустые ячейки перед первым числом
	for i := 0; i < start; i++ {
		fmt.Print("   ")
	}

	col := start
	for day := 1; day <= days; day++ {
		if day == mark {
			fmt.Printf("*%2d", day)
		} else {
			fmt.Printf(" %2d", day)
		}
		col++
		if col == 7 {
			fmt.Println()
			col = 0
		}
	}

	//если последняя неделя не закончилась воскресеньем то закрываем строку
	if col != 0 {
		fmt.Println()
	}
}

// CountDays считает рабочие дни и выходные в определенном месяце
func CountDays(year int, month time.Month) (workdays, weekend int) {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	days := last.Day()

	for day := 1; day <= days; day++ {
		d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

		switch d.Weekday() {
		case time.Saturday, time.Sunday:
			weekend++
		default:
			workdays++
		}
	}
	return workdays, weekend
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()

	w, e := CountDays(2026, time.September)
	fmt.Printf("September 2026: %d workdays, %d weekend days\n", w, e)

	w, e = CountDays(2027, time.February)
	fmt.Printf("February 2027: %d workdays, %d weekend days\n", w, e)
}
