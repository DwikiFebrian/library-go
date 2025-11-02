package main

import (
	"fmt"
	"container/ring"
	"strconv"
)

// circular list

func main() {
	data := ring.New(5)

	for i := 0; i <  data.Len(); i++ {
		data.Value = "Value " + strconv.Itoa(i)
		data = data.Next()
	}

	data.Do(func(value any)  {
		fmt.Println(value)
	})
}