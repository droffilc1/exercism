// Package differenceofsquares implements difference between the square of sum
// and the sum of squares for the first n numbers.
package differenceofsquares

func SquareOfSum(n int) int {
	s := n * (n + 1) / 2
	return s * s
}

func SumOfSquares(n int) int {
	return n * (n + 1) * (2*n + 1) / 6
}

func Difference(n int) int {
	return SquareOfSum(n) - SumOfSquares(n)
}
