package main

import (
	"flag"
)

var (
	passLength   int
	useSymbols   bool
	useNumbers   bool
	useUppercase bool
)

func main() {
	flag.IntVar(&passLength, "len", 8, "Password Length")
	flag.BoolVar(&useSymbols, "symbols", false, "Use symbols")
	flag.BoolVar(&useNumbers, "numbers", false, "Use numbers")
	flag.BoolVar(&useUppercase, "uppercase", false, "Use uppercase letters")
	flag.Parse()

	// fmt.Println("Password Length:", passLength)
	// fmt.Println("Use Symbols:", useSymbols)
	// fmt.Println("Use Numbers:", useNumbers)
	// fmt.Println("Use Uppercase:", useUppercase)

	password := make([]byte, passLength)

}
