package main

import (
	"fmt"
)

func main() {
	//1.在主函数创建一个双向通道
	numChan := make(chan int, 10)
	//2.将通道传递给producer负责生产
	go producer(numChan)
	//3.将通道传递给consumer负责消费
	go consumer(numChan)

}
func producer(out chan<- int) {
	for i := 0; i < 10; i++ {
		out <- i
		fmt.Println("向管道中写入操作: ", i)
	}
}

func consumer(in <-chan int) {
	for v := range in {
		fmt.Println("从管道中读取操作: ", v)
	}
}
