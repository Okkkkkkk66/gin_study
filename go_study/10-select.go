package main

import (
	"fmt"
	"time"
)

func main() {
	chan1 := make(chan int)
	chan2 := make(chan int)

	go func() {
		for {
			fmt.Println("监听中。。。。。。")
			select {
			case data := <-chan1:
				fmt.Println("从chan1中读取操作: ", data)
			case data := <-chan2:
				fmt.Println("从chan2中读取操作: ", data)
			}
		}
	}()

	go func() {
		for i := 0; i < 10; i++ {
			chan1 <- i
			time.Sleep(1 * time.Second)
		}
	}()

	go func() {
		for i := 0; i < 10; i++ {
			chan2 <- i
			time.Sleep(2 * time.Second)
		}
	}()

	for i := 0; i < 10; i++ {
		fmt.Println("主函数中读取操作: ", i)
		time.Sleep(3 * time.Second)
	}
}
