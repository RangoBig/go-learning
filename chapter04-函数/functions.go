package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("=== 第四章：函数 ===")

	// 1. 基本函数调用
	result := add(3, 5)
	fmt.Printf("add(3, 5) = %d\n", result)

	// 2. 多返回值
	sum, diff := calculate(10, 4)
	fmt.Printf("calculate(10, 4): sum=%d, diff=%d\n", sum, diff)

	// 3. 命名返回值
	area, perimeter := rectangle(5, 3)
	fmt.Printf("矩形(5x3): 面积=%.2f, 周长=%.2f\n", area, perimeter)

	// 4. 忽略返回值
	sum, _ = calculate(8, 2)
	fmt.Printf("只取和: %d\n", sum)

	// 5. 变长参数
	total := sumAll(1, 2, 3, 4, 5)
	fmt.Printf("sumAll(1-5) = %d\n", total)

	nums := []int{10, 20, 30}
	total = sumAll(nums...) // 展开切片
	fmt.Printf("sumAll(slice) = %d\n", total)

	// 6. 函数作为参数
	doubled := apply(5, func(n int) int {
		return n * 2
	})
	fmt.Printf("apply(5, double) = %d\n", doubled)

	// 7. 函数作为返回值
	multiplier := makeMultiplier(3)
	result = multiplier(4)
	fmt.Printf("makeMultiplier(3)(4) = %d\n", result)

	// 8. 闭包
	counter := makeCounter()
	fmt.Printf("Counter: %d\n", counter()) // 1
	fmt.Printf("Counter: %d\n", counter()) // 2
	fmt.Printf("Counter: %d\n", counter()) // 3

	// 9. 递归
	fmt.Printf("斐波那契(10) = %d\n", fibonacci(10))
	fmt.Printf("阶乘(5) = %d\n", factorial(5))

	// 10. 延迟执行 defer
	deferExample()

	// 11. 函数类型和自定义类型
	type Calculator func(int, int) int
	var calc Calculator = add
	fmt.Printf("Calculator type: %d\n", calc(2, 3))

	// 12. 匿名函数立即执行
	msg := func() string {
		return "立即执行的匿名函数"
	}()
	fmt.Println(msg)

	// 13. 字符串处理函数示例
	processed := processString("hello world", strings.ToUpper)
	fmt.Printf("处理后: %s\n", processed)
}

// 基本函数
func add(a, b int) int {
	return a + b
}

// 多返回值函数
func calculate(a, b int) (int, int) {
	sum := a + b
	diff := a - b
	return sum, diff
}

// 命名返回值
func rectangle(width, height float64) (area, perimeter float64) {
	area = width * height
	perimeter = 2 * (width + height)
	return // 裸返回，自动返回命名值
}

// 变长参数
func sumAll(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 函数作为参数
func apply(n int, fn func(int) int) int {
	return fn(n)
}

// 函数作为返回值（闭包）
func makeMultiplier(factor int) func(int) int {
	return func(n int) int {
		return n * factor
	}
}

// 闭包计数器
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// 递归：斐波那契
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// 递归：阶乘
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

// defer 示例
func deferExample() {
	fmt.Println("\n--- defer 示例 ---")
	defer fmt.Println("第1个 defer（最后执行）")
	defer fmt.Println("第2个 defer")
	defer fmt.Println("第3个 defer（最先执行）")
	fmt.Println("普通语句")
	// 执行顺序：普通语句 -> 第3个 -> 第2个 -> 第1个（栈）
}

// 字符串处理
func processString(s string, processor func(string) string) string {
	return processor(s)
}
