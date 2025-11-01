package main

import (
	"fmt"
	"errors"
)

var (
	validationError = errors.New("validation error")
	notFoundError	= errors.New("not found error")
)

func GetByID(id string) error {
	if id == "" {
		return validationError
	}

	if id != "Joko" {
		return notFoundError
	}

	return nil
}

func main() {
	err := GetByID("Budi")

	if err != nil {
		if errors.Is(err, validationError) {
			fmt.Println("validation error")
		} else if errors.Is(err, notFoundError) {
			fmt.Println("not found error")
		} else {
			fmt.Println("unknown error")
		}
	}
}