// Package phonenumber implements clean up of phone numbers.
package phonenumber

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

func Number(phoneNumber string) (string, error) {
	phoneNumber = strings.ReplaceAll(phoneNumber, " ", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, "-", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, ".", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, "(", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, ")", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, "+", "")
	replacePrefix := func(s, prefix, replacement string) string {
		if after, found := strings.CutPrefix(s, prefix); found {
			return replacement + after
		}
		return s
	}
	phoneNumber = replacePrefix(phoneNumber, "1", "")

	if err := checkVars(phoneNumber); err != nil {
		return "", err
	}
	if !isValid(phoneNumber) {
		return "", fmt.Errorf("invalid number: %q", phoneNumber)
	}
	return phoneNumber, nil
}

func AreaCode(phoneNumber string) (string, error) {
	newPhoneNumber, err := Number(phoneNumber)
	if err != nil {
		return "", fmt.Errorf("getting number: %w", err)
	}
	return newPhoneNumber[:3], nil
}

func Format(phoneNumber string) (string, error) {
	newPhoneNumber, err := Number(phoneNumber)
	if err != nil {
		return "", fmt.Errorf("getting number: %w", err)
	}

	return fmt.Sprintf("(%s) %s-%s", newPhoneNumber[:3], newPhoneNumber[3:6], newPhoneNumber[6:]), nil
}

func isValid(s string) bool {
	return len(s) == 10 && s[0] >= '2' && s[3] >= '2'
}

func checkVars(s string) error {
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			return errors.New("letters are not permitted")
		case unicode.IsPunct(r):
			return errors.New("punctuations are not permitted")
		}
	}
	return nil
}
