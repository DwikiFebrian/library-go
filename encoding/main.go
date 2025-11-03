package main

import (
	"encoding/base64"
	"fmt"
)

func main() {
	kata := "joko gibr"
	enc := base64.StdEncoding.EncodeToString([]byte(kata))

	fmt.Println(enc)

	dec, err := base64.StdEncoding.DecodeString(enc)

	if err != nil {
		fmt.Println("error", err.Error())
	} else {
		fmt.Println(string(dec))
	}

	
}