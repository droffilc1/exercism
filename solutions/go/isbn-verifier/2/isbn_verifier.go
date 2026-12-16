// Package isbnverifier verifies validity of isbn-10.
package isbnverifier

import "strings"

// IsValidISBN calculates the validity of the input as an ISBN.
func IsValidISBN(isbn string) bool {
	isbn = strings.ReplaceAll(isbn, "-", "")
	if len(isbn) != 10 {
		return false
	}

	sum := 0
	for i := range 10 {
		weight := 10 - i

		var digit int
		if isbn[i] == 'X' && i == 9 {
			digit = 10
		} else if isbn[i] >= '0' && isbn[i] <= '9' {
			digit = int(isbn[i] - '0')
		} else {
			return false
		}
		sum += weight * digit
	}
	return sum%11 == 0
}
