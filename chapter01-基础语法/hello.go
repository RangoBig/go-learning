package main

import "fmt"

func main() {
	// 变量声明的多种方式
	var name string = "Go语言"
	version := "1.21"
	var year int = 2009

	// 常量
	const PI = 3.14159

	// iota 枚举
	const (
		Monday = iota
		Tuesday
		Wednesday
		Thursday
		Friday
		Saturday
		Sunday
	)

	fmt.Println("=== 第一章：基础语法 ===")
	fmt.Printf("语言: %s\n版本: %s\n诞生年份: %d\n", name, version, year)
	fmt.Printf("PI = %f\n", PI)
	fmt.Printf("Sunday 的值 = %d\n", Sunday)

	// 零值
	var num int
	var str string
	var flag bool
	fmt.Printf("零值: int=%d, string=%q, bool=%t\n", num, str, flag)
}
