package main

import "fmt"

func main() {
	fmt.Println("=== 第三章：控制结构 ===")

	// ========== if 语句 ==========
	fmt.Println("\n--- if 语句 ---")
	score := 85

	if score >= 90 {
		fmt.Println("优秀")
	} else if score >= 80 {
		fmt.Println("良好")
	} else if score >= 70 {
		fmt.Println("中等")
	} else {
		fmt.Println("需要努力")
	}

	// if 语句中声明变量（作用域只在 if 块内）
	if age := 18; age >= 18 {
		fmt.Println("已成年")
	} else {
		fmt.Println("未成年")
	}
	// age 在这里不可用

	// ========== for 循环 ==========
	fmt.Println("\n--- for 循环 ---")

	// 标准 for 循环
	fmt.Print("标准 for: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// 条件 for（类似 while）
	fmt.Print("条件 for: ")
	n := 0
	for n < 5 {
		fmt.Printf("%d ", n)
		n++
	}
	fmt.Println()

	// 无限循环
	fmt.Println("无限循环 (break 退出):")
	count := 0
	for {
		if count >= 3 {
			fmt.Println("  退出循环")
			break
		}
		fmt.Printf("  第 %d 次\n", count+1)
		count++
	}

	// continue 跳过当前迭代
	fmt.Print("偶数: ")
	for i := 0; i < 10; i++ {
		if i%2 != 0 {
			continue
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// range 遍历
	fmt.Println("\n--- range 遍历 ---")

	// 遍历数组/切片
	nums := []int{10, 20, 30, 40, 50}
	fmt.Println("遍历切片:")
	for index, value := range nums {
		fmt.Printf("  nums[%d] = %d\n", index, value)
	}

	// 只需要值
	fmt.Print("只取值: ")
	for _, v := range nums {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// 只需要索引
	fmt.Print("只取索引: ")
	for i := range nums {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// 遍历 map
	fmt.Println("\n遍历 map:")
	scores := map[string]int{
		"张三": 90,
		"李四": 85,
		"王五": 88,
	}
	for name, score := range scores {
		fmt.Printf("  %s: %d\n", name, score)
	}

	// 遍历字符串
	fmt.Println("\n遍历字符串 (按 rune):")
	str := "Hello, 世界"
	for i, ch := range str {
		fmt.Printf("  索引 %d: %c (码点: %d)\n", i, ch, ch)
	}

	// ========== switch 语句 ==========
	fmt.Println("\n--- switch 语句 ---")

	// 基本 switch
	day := "Tuesday"
	switch day {
	case "Monday":
		fmt.Println("星期一，工作日")
	case "Tuesday", "Wednesday", "Thursday":
		fmt.Println("工作日的中间")
	case "Friday":
		fmt.Println("周五，准备周末")
	case "Saturday", "Sunday":
		fmt.Println("周末愉快！")
	default:
		fmt.Println("未知的日期")
	}

	// switch 不带表达式（替代多个 if-else）
	num := 75
	switch {
	case num < 50:
		fmt.Println("不及格")
	case num < 60:
		fmt.Println("及格")
	case num < 80:
		fmt.Println("良好")  // 匹配到这里
	case num >= 90:
		fmt.Println("优秀")
	}

	// switch 语句中使用 fallthrough
	fmt.Println("\nfallthrough 示例:")
	rating := "B"
	switch rating {
	case "A":
		fmt.Println("优秀评级")
	case "B":
		fmt.Println("良好评级")  // 先执行
		fallthrough
	case "C":
		fmt.Println("继续加油")  // fallthrough 会继续执行这个 case
	case "D":
		fmt.Println("需要努力")
	}

	// switch 判断类型
	fmt.Println("\n类型判断:")
	checkType := func(i interface{}) {
		switch v := i.(type) {
		case int:
			fmt.Printf("整型: %d\n", v)
		case string:
			fmt.Printf("字符串: %s (长度%d)\n", v, len(v))
		case bool:
			fmt.Printf("布尔: %t\n", v)
		case []int:
			fmt.Printf("整型切片: %v\n", v)
		default:
			fmt.Printf("未知类型: %T\n", v)
		}
	}

	checkType(42)
	checkType("Hello")
	checkType(true)
	checkType([]int{1, 2, 3})
	checkType(3.14)

	fmt.Println("\n=== 第三章结束 ===")
}
