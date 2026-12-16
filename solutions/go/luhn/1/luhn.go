// Package luhn implements the luhn algorithm.
package luhn

import "strings"

// Valid determines whether a number is valid as per luhn formula
func Valid(id string) bool {
	sum := 0
	id = strings.ReplaceAll(id, " ", "")
	if len(id) <= 1 {
		return false
	}
	idLength := len(id) - 1
	for i := idLength; i >= 0; i-- {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
		digit := int(id[i] - '0')
		offset := idLength - i
		if offset%2 == 0 {
			sum = sum + digit
		} else if digit < 5 {
			sum = sum + 2*digit
		} else {
			sum = sum + 2*digit - 9
		}
	}
	return sum%10 == 0
}
