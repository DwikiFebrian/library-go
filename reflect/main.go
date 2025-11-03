package main

import (
	"fmt"
	"reflect"
)

// buat liat struktur code

type Orang struct {
	Nama string `required:"true" max: "10"`
}

func IsValid(value any) (result bool) {
	result = true
	t := reflect.TypeOf(value)
	for i:= 0; i < t.NumField(); i++ {
		f := t.Field(i) 
		if f.Tag.Get("required") == "true" {
			data := reflect.ValueOf(value).Field(i).Interface()
			result = data != ""
			if result == false {
				return result
			}
		}
	}
	return result
}

func main() {

	orangSatu := Orang{""}
	orangType := reflect.TypeOf(orangSatu)
	orangField := orangType.Field(0)
	fmt.Println(orangField.Tag.Get("required"))
	fmt.Println(orangField.Tag.Get("max"))

	fmt.Println(orangField)

	orangDua := Orang{""}

	fmt.Println(IsValid(orangDua))

}