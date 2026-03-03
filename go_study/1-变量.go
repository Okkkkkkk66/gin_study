package main

import "fmt"

func main() {
	//变量定义 : var
	//常量定义: const

	//01-先定义变量再赋值 var 变量名 数据类型
	var name string
	name = "张三"
	fmt.Println(name)

	//02-定义变量并赋值 var 变量名 数据类型 = 值
	var age int = 18
	fmt.Println(age)

	//03-自动推导类型 var 变量名 = 值
	var sex = "男"
	address := "中国"
	fmt.Println(sex, address)
}
