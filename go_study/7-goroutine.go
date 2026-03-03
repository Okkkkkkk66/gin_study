package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	count := 0
	lock := sync.Mutex{}
	go func() {
		for {
			lock.Lock()
			fmt.Println("这是子线程：", count)
			count++
			time.Sleep(1 * time.Second)
			lock.Unlock()
		}
	}()
	for {
		lock.Lock()
		fmt.Println("这是主线程：", count)
		count++
		time.Sleep(1 * time.Second)
		lock.Unlock()
	}

}
