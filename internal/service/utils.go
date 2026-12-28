package service

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var (
	ErrValidationMoreLongerCode = errors.New("Параметр code превышает допустимую длину")
	ErrValidationHasNumber      = errors.New("Код валюты содержит цифры")
	ErrValidationLowerCase      = errors.New("Код существующей валюты в нижнем регистре")
	ErrValidationSpecialChars   = errors.New("Код валюты содержит специальные символы")
	ErrValidationLessLongerCode = errors.New("Код валюты короче допустимой длины")
)

func getCodes(codes string) (string, string) {
	base := codes[:3]
	target := codes[3:]

	return base, target
}

func hasLower(s string) bool {
	return strings.IndexFunc(s, unicode.IsLower) != -1
}

func hasNumber(s string) bool {
	return regexp.MustCompile(`\d+`).MatchString(s)
}

func hasSpecialChars(s string) bool {
	for _, r := range s {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return true
		}
	}
	return false
}

func hasUpper(s string) bool {
	for _, r := range s {
		if unicode.IsUpper(r) {
			return true
		}
	}
	return false
}

func currencyValid(code string) error {
	if len(code) > 3 {
		return ErrValidationMoreLongerCode
	}

	if len(code) < 3 {
		return ErrValidationLessLongerCode
	}

	if hasNumber(code) {
		return ErrValidationHasNumber
	}

	if hasLower(code) {
		return ErrValidationLowerCase
	}

	if hasSpecialChars(code) {
		return ErrValidationSpecialChars
	}
	return nil
}
