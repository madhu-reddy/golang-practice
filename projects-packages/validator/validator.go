// Package validator provides input validation utility functions.
package validator

import (
	"regexp"
	"strings"
)

// IsEmail checks whether a string is a valid email address format.
func IsEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(email)
}

// IsURL checks whether a string is a valid URL format (http or https).
func IsURL(url string) bool {
	pattern := `^https?://[a-zA-Z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(url)
}

// IsNumeric checks whether a string contains only digits.
func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	pattern := `^[0-9]+$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(s)
}

// IsAlpha checks whether a string contains only alphabetic characters.
func IsAlpha(s string) bool {
	if s == "" {
		return false
	}
	pattern := `^[a-zA-Z]+$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(s)
}

// IsStrongPassword checks whether a password meets strength requirements:
// at least 8 characters, one uppercase, one lowercase, one digit, one special character.
func IsStrongPassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSpecial := regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"|,.<>/?]`).MatchString(password)
	return hasUpper && hasLower && hasDigit && hasSpecial
}

// IsNotEmpty checks whether a string is not empty after trimming whitespace.
func IsNotEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

// IsInRange checks whether an integer is within a given inclusive range.
func IsInRange(n, min, max int) bool {
	return n >= min && n <= max
}
