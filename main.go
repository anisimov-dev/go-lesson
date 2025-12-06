package main

import (
	"fmt"
	"math"
	"strconv"
)

func FibonacciIterative(n int) int {
	if n <= 1 {
		return n
	}

	a, b := 0, 1

	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

func FibonacciRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return FibonacciRecursive(n-1) + FibonacciRecursive(n-2)
}

func IsPrime(n int) bool {
	if n == 2 {
		return true
	}

	if n <= 1 || n%2 == 0 {
		return false
	}

	limit := int(math.Sqrt(float64(n)))

	for i := 3; i <= limit; i += 2 {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func IsBinaryPalindrome(n int) bool {
	if n < 0 {
		return false
	}

	val := strconv.FormatInt(int64(n), 2)
	for i := 0; i <= len(val)/2; i++ {
		len := len(val) - 1
		if val[i] != val[len-i] {
			return false
		}
	}
	return true
}

func ValidParentheses(s string) bool {

	strLen := len(s)
	brackets := map[rune]rune{'{': '}', '[': ']', '(': ')'}

	for i, f, n := 0, 1, strLen-1; i < strLen; i, f, n = i+1, f+1, n-1 {
		if f >= strLen {
			continue
		}

		if brackets[rune(s[i])] == rune(s[f]) || brackets[rune(s[i])] == rune(s[n]) {
			return true
		}
	}
	return false
}

func Increment(num string) int {
	if num == "" {
		return 0
	}

	result := 0
	for _, ch := range num {
		if ch != '0' && ch != '1' {
			return 0
		}
		result = (result << 1) | int(ch-'0')
	}
	return result + 1
}

func main() {
	// Невеликі демонстраційні виклики (для наочного запуску `go run .`)
	fmt.Println("FibonacciIterative(10):", FibonacciIterative(10)) // очікуємо 55
	fmt.Println("FibonacciRecursive(10):", FibonacciRecursive(10)) // очікуємо 55

	fmt.Println("IsPrime(2):", IsPrime(2))   // true
	fmt.Println("IsPrime(15):", IsPrime(15)) // false
	fmt.Println("IsPrime(29):", IsPrime(29)) // true

	fmt.Println("IsBinaryPalindrome(7):", IsBinaryPalindrome(7))           // true (111)
	fmt.Println("IsBinaryPalindrome(6):", IsBinaryPalindrome(6))           // false (110)
	fmt.Println(`ValidParentheses("[]{}()"):`, ValidParentheses("[]{}()")) // true
	fmt.Println(`ValidParentheses("[{]}"):`, ValidParentheses("[{]}"))     // false

	fmt.Println(`Increment("101") ->`, Increment("101")) // 6
}
