package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(isPalindrome("racecar"))
	fmt.Println(isPalindromeRecursive("racecar", true))
}

func isPalindrome(input string) bool {
	if len(input) <= 1 {
		return false
	}
	palindrome := true
	input = strings.ToLower(input)
	for i := 0; i < len(input)/2; i++ {
		if input[i] != input[len(input)-i-1] {
			palindrome = false
			break
		}
	}
	return palindrome
}

func isPalindromeRecursive(input string, first bool) bool {
	// base cases
	if len(input) == 1 {
		return !first
	}
	if len(input) == 2 {
		return input[0] == input[1]
	}
	// recursion
	if input[0] == input[len(input)-1] {
		return isPalindromeRecursive(input[1:len(input)-1], false)
	}
	return false
}
