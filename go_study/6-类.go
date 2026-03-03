package main

import "fmt"

type PGetInfo interface {
	GetInfo() string
}

type Person struct {
	name   string
	age    int
	gender string
}

type Student struct {
	Person
	score int
}

func (p *Person) GetInfo() string {
	return fmt.Sprintf("name: %s, age: %d, gender: %s", p.name, p.age, p.gender)
}

func (s *Student) GetInfo() string {
	return fmt.Sprintf("%s, score: %d", s.Person.GetInfo(), s.score)
}

func main() {
	s1 := &Student{
		Person: Person{
			name:   "张三",
			age:    18,
			gender: "男",
		},
		score: 90,
	}
	fmt.Println(s1.GetInfo())
}
