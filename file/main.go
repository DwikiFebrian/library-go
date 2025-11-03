package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func bikinFileBaru (name string, pesan string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0666)

	if err != nil {
		return err
	}

	defer file.Close()
	file.WriteString(pesan)
	return nil
}

func bacaFile(name string) (string, error) {
	file, err := os.OpenFile(name, os.O_RDONLY, 0666)

	if err != nil {
		return "", err
	}

	defer file.Close()
	render := bufio.NewReader(file)
	var message string

	for {
		line, _, err := render.ReadLine()
		if err == io.EOF {
			break
		}

		message += string(line)
	}

	return message, nil
}


func main() {
	// bikinFileBaru("supersemar", "ini rahasia")

	result, _ := bacaFile("supersemar")
	fmt.Println(result)
}