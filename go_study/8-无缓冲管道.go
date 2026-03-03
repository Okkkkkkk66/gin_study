package main

import (
	"fmt"
	"time"
)

func main() {
	// strChan := make(chan string)
	intChan := make(chan int, 1)
	// go func(ch chan int) {
	// 	for i := range ch {
	// 		fmt.Println(i)
	// 	}
	// }(intChan)
	go func() {
		for i := 0; i < 50; i++ {
			data := <-intChan
			fmt.Println(data)
		}
	}()
	for i := 0; i < 50; i++ {
		intChan <- i
	}

	time.Sleep(5 * time.Second)
}
