package main 

import (
	"fmt"
	"strconv"
)

// Atoi -> str to int
// Itoa -> int to str
// parseBool -> str to bool
// parseFloat -> str to float
// parseInt -> str to int64
// FormatBool -> bool to str
// FormatFloat -> FLoat to str
// FormatInt -> Int64 to str

func main() {

	hasil, err := strconv.ParseBool("true")
	if err == nil {
		fmt.Println(hasil)
	} else {
		fmt.Println("Error", err.Error())
	}

	hasil2:= strconv.Itoa(1000)
	fmt.Println(hasil2)

}