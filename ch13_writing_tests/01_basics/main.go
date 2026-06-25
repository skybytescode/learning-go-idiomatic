package main

import (
	"errors"
	"fmt"
)

// Functions to test
func Add(a, b int) int { return a + b }

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func IsPalindrome(s string) bool {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(Add(2, 3))
	r, err := Divide(10, 3)
	fmt.Println(r, err)
	fmt.Println(IsPalindrome("racecar"))
	fmt.Println(IsPalindrome("hello"))
}
