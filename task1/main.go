package main

import (
	"fmt"
	"time"
)

const CalWidth = 21

func PrintCalendar(year int, month time.Month, mark int) {
	firstDay := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	title := firstDay.Format("January 2006")
	pad := (CalWidth - len(title)) / 2
	fmt.Printf("%*s%s\n", pad, "", title)
	fmt.Println("Mo Tu We Th Fr Sa Su")

	startDay := int(firstDay.Weekday())
	if startDay == 0 {
		startDay = 7
	}

	for i := 1; i < startDay; i++ {
		fmt.Print("   ")
	}

	for d := 1; d <= daysInMonth; d++ {
		if d == mark {
			fmt.Printf("%3s", fmt.Sprintf("*%d", d))
		} else {
			fmt.Printf("%3d", d)
		}

		currentDay := int(time.Date(year, month, d, 0, 0, 0, 0, time.UTC).Weekday())
		if currentDay == 0 || d == daysInMonth {
			fmt.Println()
		}
	}
}

func CountDays(year int, month time.Month) (weekdays, weekend int) {
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	for d := 1; d <= daysInMonth; d++ {
		dayOfWeek := time.Date(year, month, d, 0, 0, 0, 0, time.UTC).Weekday()
		if dayOfWeek == time.Saturday || dayOfWeek == time.Sunday {
			weekend++
		} else {
			weekdays++
		}
	}
	return
}

func main() {
	PrintCalendar(2026, time.September, 15)
	fmt.Println()
	PrintCalendar(2026, time.November, 0)
	fmt.Println()
	PrintCalendar(2027, time.February, 0)
	fmt.Println()

	w1, e1 := CountDays(2026, time.September)
	fmt.Printf("September 2026: %d workdays, %d weekend days\n", w1, e1)

	w2, e2 := CountDays(2027, time.February)
	fmt.Printf("February 2027: %d workdays, %d weekend days\n", w2, e2)
}
