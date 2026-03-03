package main

import (
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:8080")

	if err != nil {
		fmt.Println("连接失败：", err)
	}

	// 发送数据
	conn.Write([]byte("hello server"))

	// 接收数据
	buffer := make([]byte, 1024)
	Rn, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("读取数据失败: ", err)
		return
	}
	fmt.Println("读取到数据: ", string(buffer[:Rn]))
}
