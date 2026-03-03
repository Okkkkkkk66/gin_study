package main

import (
	"fmt"
)

type UserModel struct {
	ID   int
	Name string
	Age  int
}

func (u *UserModel) GetInfo() string {
	return fmt.Sprintf("ID: %d, Name: %s, Age: %d", u.ID, u.Name, u.Age)
}

func main() {
	//字符串定义 : var 变量名 string
	var str1 string = "hello world"
	usage := `
		这是一个字符串
		可以跨越多行
	`
	fmt.Println(usage)
	fmt.Println(str1)
	fmt.Println(len(str1))

	nums := []int{1, 2, 3, 4, 5}
	fmt.Println(nums)
	for _, num := range nums {
		fmt.Println(num)
	}

	names := make([]string, 0)
	names = append(names, "张三", "李四", "王五")
	fmt.Println(names)

	fmt.Println("------------------")
	user := &UserModel{ID: 1001, Name: "张三", Age: 18}
	fmt.Println(user.GetInfo())

	fmt.Println("------------------")
	user2 := &UserModel{ID: 1002, Name: "张三", Age: 18}
	fmt.Println(user2.GetInfo())
}
