package main

import (
	"fmt"
	"strconv"
)

type Money int

func (m Money) String() string {
	n := int(m)
	minus := false
	if n < 0 {
		minus = true
		n = -n
	}

	s := strconv.Itoa(n)
	result := ""
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			result += " "
		}
		result += string(ch)
	}

	if minus {
		result = "-" + result
	}
	return result + " KZT"
}

const MaxBooks = 3
const FinePerDay Money = 100

type Account struct {
	Name     string
	Borrowed []int
	Fines    Money
}

// Borrow с указателем (*Account), потому что она меняет аккаунт:
// добавляет книгу в Borrowed. Со значением (a Account) метод работал бы
// с копией, и настоящий аккаунт не изменился бы.
// А String только читает данные и ничего не меняет,
// поэтому ей хватает value receiver (копии).
func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return fmt.Errorf("%s has unpaid fines of %s", a.Name, a.Fines)
	}
	if len(a.Borrowed) >= MaxBooks {
		return fmt.Errorf("%s has reached the limit of %d books", a.Name, MaxBooks)
	}
	for _, b := range a.Borrowed {
		if b == id {
			return fmt.Errorf("book %d is already borrowed by %s", id, a.Name)
		}
	}

	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	for i, b := range a.Borrowed {
		if b == id {
			// тут убираем книгу из списка
			a.Borrowed = append(a.Borrowed[:i], a.Borrowed[i+1:]...)
			a.Fines += Money(daysLate) * FinePerDay
			return nil
		}
	}
	return fmt.Errorf("%s has not borrowed book %d", a.Name, id)
}

func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount <= 0 {
		return 0, fmt.Errorf("amount must be positive")
	}

	if amount >= a.Fines {
		change = amount - a.Fines
		a.Fines = 0
	} else {
		a.Fines -= amount
	}
	return change, nil
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d book(s) %v, fines %s", a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}

func main() {
	fmt.Println(Money(1250000), "|", Money(-500), "|", Money(0), "|", Money(999))

	acc := Account{Name: "Aruzhan"}
	for _, id := range []int{101, 205, 101, 310, 412} {
		err := acc.Borrow(id)
		if err != nil {
			fmt.Println("error:", err)
		}
	}
	fmt.Println(acc)

	err := acc.Return(205, 4)
	if err != nil {
		fmt.Println("error:", err)
	}
	err = acc.Return(999, 0)
	if err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println(acc)
	//брать книгу, когда естбь штраф
	err = acc.Borrow(500)
	if err != nil {
		fmt.Println("error:", err)
	}

	// платим штраф
	change, err := acc.Pay(300)
	fmt.Printf("paid %s, change: %s %v\n", Money(300), change, err)
	change, err = acc.Pay(1000)
	fmt.Printf("paid %s, change: %s %v\n", Money(1000), change, err)

	// теперь штрафов нет, можно взять книгу
	err = acc.Borrow(500)
	if err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println(acc)
}
