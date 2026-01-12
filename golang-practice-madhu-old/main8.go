package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

func encodeWithMD5(str string) string {
	fmt.Println(str)
	fmt.Println([]byte(str))
	var hashCode = md5.Sum([]byte(str))
	fmt.Println(hashCode)
	return hex.EncodeToString(hashCode[:])
}

func main() {
	var password string
	fmt.Scanln(&password)

	fmt.Println("Password encrypted to: ", encodeWithMD5(password))
}
