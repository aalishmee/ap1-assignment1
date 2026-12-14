package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Item interface {
	ID() string
	Title() string
	LoanDays() int
	String() string
}

type Book struct {
	id     string
	title  string
	author string
	pages  int
}

type Magazine struct {
	id    string
	title string
	issue int
}

type DVD struct {
	id      string
	title   string
	minutes int
}

func (b Book) ID() string    { return b.id }
func (b Book) Title() string { return b.title }
func (b Book) LoanDays() int { return 21 }
func (b Book) String() string {
	return fmt.Sprintf("B-%s The Gopher's Handbook by A. Gopher, 352 pages", b.id)
}

func (m Magazine) ID() string     { return m.id }
func (m Magazine) Title() string  { return m.title }
func (m Magazine) LoanDays() int  { return 7 }
func (m Magazine) String() string { return fmt.Sprintf("Magazine %s \"%s\"", m.id, m.title) }

func (d DVD) ID() string     { return d.id }
func (d DVD) Title() string  { return d.title }
func (d DVD) LoanDays() int  { return 3 }
func (d DVD) String() string { return fmt.Sprintf("DVD %s \"%s\"", d.id, d.title) }

type ByTitle []Item

func (b ByTitle) Len() int      { return len(b) }
func (b ByTitle) Swap(i, j int) { b[i], b[j] = b[j], b[i] }
func (b ByTitle) Less(i, j int) bool {
	return strings.ToLower(b[i].Title()) < strings.ToLower(b[j].Title())
}

func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, it.LoanDays())
}

func Describe(it Item) string {
	switch v := it.(type) {
	case Book:
		return fmt.Sprintf("B-%s %s", v.id, v.title)
	case Magazine:
		return fmt.Sprintf("Magazine %s \"%s\"", v.id, v.title)
	case DVD:
		return fmt.Sprintf("DVD %s \"%s\"", v.id, v.title)
	}
	return ""
}

func main() {
	items := []Item{
		Magazine{"M-3", "Algorithms Today", 7},
		Magazine{"M-7", "Go Monthly", 42},
		DVD{"D-1", "Gophers in Space", 95},
		Book{"B-1", "The Gopher's Handbook", "A. Gopher", 352},
		Book{"B-2", "Web Apps with Gin", "D. Coder", 280},
	}

	sort.Sort(ByTitle(items))

	borrowed := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)

	for _, it := range items {
		switch v := it.(type) {
		case Magazine:
			fmt.Printf("%-3s %-20s issue %-2d      due %s\n", v.id, v.title, v.issue, DueDate(it, borrowed).Format("02 Jan 2006"))
		case DVD:
			fmt.Printf("%-3s %-20s %d min        due %s\n", v.id, v.title, v.minutes, DueDate(it, borrowed).Format("02 Jan 2006"))
		case Book:
			fmt.Printf("%-3s %-20s by %s, %d pages due %s\n", v.id, v.title, v.author, v.pages, DueDate(it, borrowed).Format("02 Jan 2006"))
		}
	}

	fmt.Println(Describe(items[0]))
	fmt.Println(Describe(items[2]))
}
