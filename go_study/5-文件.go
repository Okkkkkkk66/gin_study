package main

import (
	"fmt"
	"os"
)

func main() {
	f1, _ := os.Open("4-string.go")
	buffer := make([]byte, 1024)
	defer func() {
		f1.Close()
		fmt.Println("close file")
	}()
	n, err := f1.Read(buffer)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("len: ", n)
	fmt.Println(string(buffer))
}
