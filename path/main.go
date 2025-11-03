package main

import (
	"fmt"
	"path"
	"path/filepath"
)

func main() {
	fmt.Println(path.Dir("hello/world.go"))
	fmt.Println(path.Base("hello/world.go"))
	fmt.Println(path.Ext("hello/wordl.go"))
	fmt.Println(path.Join("Hello", "World", "main.go"))

	fmt.Println(filepath.Dir("Hello/World.go"))
	fmt.Println(filepath.IsAbs("hello/world.go"))
	fmt.Println(filepath.IsLocal("Hello/world.go"))
}