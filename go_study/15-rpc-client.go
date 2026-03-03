package main

import (
	"fmt"
	"net/rpc"
)

func main() {
	client, err := rpc.Dial("tcp", "127.0.0.1:8080")
	if err != nil {
		fmt.Println("客户端连接失败!---", err)
		return
	}

	defer func() {
		client.Close()
	}()

	var resp string
	//调用服务端方法
	err = client.Call("hello.HelloWorld", "World", &resp)
	if err != nil {
		fmt.Println("调用服务端方法失败!---", err)
		return
	}

	fmt.Println("服务端返回: ", resp)
}
