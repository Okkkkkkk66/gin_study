package main

import (
	"fmt"
	"net"
	"net/rpc"
)

// 定义类对象
type World struct {
}

func (this *World) HelloWorld(name string, resp *string) error {
	*resp = "hello " + name
	fmt.Println("返回给客户端的数据为: ", *resp)
	return nil
}

func main() {
	err := rpc.RegisterName("hello", new(World))
	if err != nil {
		fmt.Println("注册失败：", err)
		return
	}

	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		fmt.Println("监听失败：", err)
		return
	}

	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("接受连接失败：", err)
		return
	}

	defer func() {
		conn.Close()
		listener.Close()
	}()

	rpc.ServeConn(conn)
}
