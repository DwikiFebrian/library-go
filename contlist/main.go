package main

import (
	"fmt"
	"container/list"
)

// linkedlist

func main() {
	var data *list.List = list.New()

	data.PushBack("Joko")
	data.PushBack("Widodo")
	data.PushBack("Gibran")

	head := data.Front()

	fmt.Println(head.Value)
	fmt.Println(head.Next().Value)

	for e := data.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}
}