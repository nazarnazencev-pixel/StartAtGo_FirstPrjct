package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Println("Это простейший калькулятор для работы с числами формата int в языке Go")
	fmt.Println("Для продолжения нажмите ENTER")
	bufio.NewReader(os.Stdin).ReadString('\n')
	fmt.Println("******************************************")
	for {
		var a, b int
		fmt.Printf("Введите число а = ")
		fmt.Scan(&a)
		fmt.Printf("Введите число b = ")
		fmt.Scan(&b)
		var c string
		fmt.Printf("Выберите процедуру -> + ; - ; * ; ^ ; /  => ")
		fmt.Scan(&c)

		var res int

		if c == "+" {
			res = sum(a, b)
		}
		if c == "-" {
			res = razn(a, b)
		}
		if c == "*" {
			res = umn(a, b)
		}
		if c == "/" {
			res = del(a, b)
		}
		if c == "^" {
			res = step(a, b)
		}

		fmt.Println(res)
		fmt.Println()
	}
}
func sum(a int, b int) int {
	c := a + b
	return c
}

func razn(a int, b int) int {
	c := a - b
	return c
}
func umn(a int, b int) int {
	c := a * b
	return c
}
func del(a int, b int) int {
	c := a / b
	return c
}
func step(a int, b int) int {
	c := 1
	for i := 0; i < b; i++ {
		c *= a
	}
	return c
}
