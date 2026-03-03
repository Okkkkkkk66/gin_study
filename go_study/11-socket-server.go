package main

import (
	"fmt"
	"net"
	"strings"
)

func main() {
	//创建监听
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		fmt.Println("监听失败: ", err)
		return
	}

	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("接受连接失败: ", err)
		return
	}
	fmt.Println("连接成功: ", conn)

	buffer := make([]byte, 1024)

	Rn, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("读取数据失败: ", err)
		return
	}
	fmt.Println("读取到数据: ", string(buffer[:Rn]))

	Ustr := strings.ToUpper(string(buffer[:Rn]))
	fmt.Println("转换后的数据: ", Ustr)
	Wn, err := conn.Write([]byte(Ustr))

	if err != nil {
		fmt.Println("写入数据失败: ", err)
		return
	}

	fmt.Println("写入数据成功: ", Ustr[:Wn])
	conn.Close()

}
