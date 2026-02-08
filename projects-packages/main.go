// projects-packages demonstrates how to organize a Go project with multiple packages.
// It imports and uses three custom packages: mathutil, stringutil, and validator.
package main

import (
	"fmt"

	"github.com/madhu-reddy/golang-practice/projects-packages/mathutil"
	"github.com/madhu-reddy/golang-practice/projects-packages/stringutil"
	"github.com/madhu-reddy/golang-practice/projects-packages/validator"
)

func main() {
	fmt.Println("=== Go Projects with Packages Demo ===")
	fmt.Println()

	// --- mathutil package ---
	fmt.Println("--- mathutil package ---")
	fmt.Printf("Add(10, 5)       = %d\n", mathutil.Add(10, 5))
	fmt.Printf("Subtract(10, 5)  = %d\n", mathutil.Subtract(10, 5))
	fmt.Printf("Multiply(10, 5)  = %d\n", mathutil.Multiply(10, 5))

	result, err := mathutil.Divide(10, 3)
	if err != nil {
		fmt.Printf("Divide error: %v\n", err)
	} else {
		fmt.Printf("Divide(10, 3)    = %.2f\n", result)
	}

	_, err = mathutil.Divide(10, 0)
	if err != nil {
		fmt.Printf("Divide(10, 0)    = error: %v\n", err)
	}

	fact, _ := mathutil.Factorial(6)
	fmt.Printf("Factorial(6)     = %d\n", fact)

	fmt.Printf("IsPrime(17)      = %t\n", mathutil.IsPrime(17))
	fmt.Printf("IsPrime(20)      = %t\n", mathutil.IsPrime(20))
	fmt.Println()

	// --- stringutil package ---
	fmt.Println("--- stringutil package ---")
	fmt.Printf("Reverse(\"hello\")       = %s\n", stringutil.Reverse("hello"))
	fmt.Printf("IsPalindrome(\"racecar\") = %t\n", stringutil.IsPalindrome("racecar"))
	fmt.Printf("IsPalindrome(\"hello\")   = %t\n", stringutil.IsPalindrome("hello"))
	fmt.Printf("WordCount(\"Go is awesome\") = %d\n", stringutil.WordCount("Go is awesome"))
	fmt.Printf("Capitalize(\"hello world\")  = %s\n", stringutil.Capitalize("hello world"))
	fmt.Printf("Truncate(\"Hello, World!\", 8) = %s\n", stringutil.Truncate("Hello, World!", 8))
	fmt.Println()

	// --- validator package ---
	fmt.Println("--- validator package ---")
	fmt.Printf("IsEmail(\"user@example.com\")  = %t\n", validator.IsEmail("user@example.com"))
	fmt.Printf("IsEmail(\"invalid-email\")     = %t\n", validator.IsEmail("invalid-email"))
	fmt.Printf("IsURL(\"https://golang.org\")  = %t\n", validator.IsURL("https://golang.org"))
	fmt.Printf("IsURL(\"not-a-url\")           = %t\n", validator.IsURL("not-a-url"))
	fmt.Printf("IsNumeric(\"12345\")           = %t\n", validator.IsNumeric("12345"))
	fmt.Printf("IsNumeric(\"123abc\")          = %t\n", validator.IsNumeric("123abc"))
	fmt.Printf("IsAlpha(\"Hello\")             = %t\n", validator.IsAlpha("Hello"))
	fmt.Printf("IsStrongPassword(\"Passw0rd!\") = %t\n", validator.IsStrongPassword("Passw0rd!"))
	fmt.Printf("IsStrongPassword(\"weak\")      = %t\n", validator.IsStrongPassword("weak"))
	fmt.Printf("IsNotEmpty(\"  hello  \")       = %t\n", validator.IsNotEmpty("  hello  "))
	fmt.Printf("IsNotEmpty(\"   \")             = %t\n", validator.IsNotEmpty("   "))
	fmt.Printf("IsInRange(5, 1, 10)           = %t\n", validator.IsInRange(5, 1, 10))
	fmt.Printf("IsInRange(15, 1, 10)          = %t\n", validator.IsInRange(15, 1, 10))
}
