package main

import (
	"fmt"
)

func main() {
	//指针定义 : var 指针名 *数据类型
	name := "张三"
	ptr := &name
	fmt.Println(ptr)
	fmt.Println(*ptr)

	name2 := new(string)
	*name2 = "李四"
	fmt.Println(*name2)
}
