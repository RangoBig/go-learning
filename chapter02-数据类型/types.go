package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("=== 第二章：数据类型 ===")

	// 整型
	var i8 int8 = 127
	var i16 int16 = -32768
	var i32 int32 = 2147483647
	var i64 int64 = 9223372036854775807
	var ui uint = 42 // 无符号整型
	fmt.Printf("整型: int8=%d, uint=%d\n", i8, ui)
	fmt.Printf("类型占用: int8=%d字节, int64=%d字节\n",
		sizeof(int8(0)), sizeof(int64(0)))

	// 浮点型
	var f32 float32 = 3.1415926535
	var f64 float64 = 3.14159265358979323846
	fmt.Printf("浮点型: float32=%.10f, float64=%.15f\n", f32, f64)

	// 布尔型
	var enabled bool = true
	var disabled bool = false
	fmt.Printf("布尔型: enabled=%t, disabled=%t\n", enabled, disabled)
	fmt.Println("逻辑运算: true && false =", true && false)

	// 字符串
	var str string = "Hello, 世界"
	fmt.Printf("字符串: %s\n", str)
	fmt.Printf("长度: %d, 字节数: %d\n", len([]rune(str)), len(str))

	// 字符串操作
	fmt.Println("子串:", str[0:5])
	fmt.Println("遍历字符:")
	for i, ch := range str {
		fmt.Printf("  [%d] %c\n", i, ch)
	}

	// 类型转换
	num := 42
	floatNum := float64(num)
	strNum := strconv.Itoa(num)
	fmt.Printf("类型转换: int=%d -> float64=%.1f -> string=%q\n", num, floatNum, strNum)

	// byte 和 rune
	var b byte = 'A' // uint8 别名
	var r rune = '中' // int32 别名，表示 Unicode 码点
	fmt.Printf("byte=%c (值=%d), rune=%c (值=%d)\n", b, b, r, r)
}

// 辅助函数：获取类型大小
func sizeof(v interface{}) int {
	switch v.(type) {
	case int8, uint8:
		return 1
	case int16, uint16:
		return 2
	case int32, uint32, float32:
		return 4
	case int64, uint64, float64, complex64:
		return 8
	default:
		return 0
	}
}
