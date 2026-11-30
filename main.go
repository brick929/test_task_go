package main

import "fmt"

const (
	digits = "9876543210"
	target = int64(200)
)

func main() {
	var expr [2*len(digits) - 1]byte
	expr[0] = digits[0]

	count := find(1, 0, 9, expr[:], 1)
	fmt.Printf("Total solutions: %d\n", count)
}

func find(i int, sum, term int64, expr []byte, n int) int {
	if i == len(digits) {
		if sum+term == target {
			fmt.Printf("%s=%d\n", expr[:n], target)
			return 1
		}
		return 0
	}

	digit := int64(digits[i] - '0')
	expr[n] = digits[i]
	nextTerm := term*10 + digit
	if term < 0 {
		nextTerm = term*10 - digit
	}
	count := find(i+1, sum, nextTerm, expr, n+1)
	expr[n] = '+'
	expr[n+1] = digits[i]
	count += find(i+1, sum+term, digit, expr, n+2)
	expr[n] = '-'
	count += find(i+1, sum+term, -digit, expr, n+2)
	return count
}
