package main

import "fmt"

type User struct {
	age int
	name string
}

func main() {
	var shamber User
	shamber.name = "Шамбер"
	shamber.age = 55

	fmt.Println("Имя - ", shamber.name, "\nВозраст - ", shamber.age)
	fmt.Scanln()
}