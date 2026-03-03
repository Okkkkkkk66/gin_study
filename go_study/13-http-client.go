package main

import (
	"fmt"
	"net/http"
)

func main() {
	client := http.Client{}
	resp, err := client.Get("https://www.baidu.com")
	if err != nil {
		fmt.Println("请求失败: ", err)
		return
	}
	ct := resp.Header.Get("Content-Type")
	date := resp.Header.Get("Date")
	server := resp.Header.Get("Server")
	fmt.Println("content-type: ", ct)
	fmt.Println("date: ", date)
	fmt.Println("server: ", server)
}
