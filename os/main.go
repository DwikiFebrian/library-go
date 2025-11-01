package main

import (
	"fmt"
	"os"
)

// os.Args -> digunakan untuk dapetin argumen yang dikirimkan waktu run file.go args
// os.Hostname() -> dipake ngambil hostname

func main() {
	arg := os.Args
	for _, arr := range arg {
		fmt.Println(arr)
	}

	hostname, err := os.Hostname()
	if err == nil {
		fmt.Println("nama host ", hostname)
	} else {
		fmt.Println("Error", err.Error())
	}
}