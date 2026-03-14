package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("=== 第五章：数组和切片 ===")

	// ========== 数组 ==========
	fmt.Println("\n--- 数组 ---")

	// 数组声明
	var arr1 [5]int                      // 默认零值
	arr2 := [3]string{"Go", "Python", "Java"} // 字面量初始化
	arr3 := [...]int{1, 2, 3, 4, 5}      // 自动推断长度

	fmt.Printf("arr1: %v (长度: %d)\n", arr1, len(arr1))
	fmt.Printf("arr2: %v (长度: %d)\n", arr2, len(arr2))
	fmt.Printf("arr3: %v (长度: %d)\n", arr3, len(arr3))

	// 数组操作
	arr1[0] = 10
	arr1[1] = 20
	fmt.Printf("修改后 arr1: %v\n", arr1)
	fmt.Printf("arr1[2] = %d\n", arr1[2])

	// 数组遍历
	fmt.Println("遍历 arr3:")
	for i, v := range arr3 {
		fmt.Printf("  [%d] = %d\n", i, v)
	}

	// 数组是值类型
	arrA := [3]int{1, 2, 3}
	arrB := arrA  // 复制整个数组
	arrB[0] = 100
	fmt.Printf("arrA = %v, arrB = %v (修改互不影响)\n", arrA, arrB)

	// 多维数组
	matrix := [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println("二维数组:")
	for i := 0; i < len(matrix); i++ {
		fmt.Printf("  %v\n", matrix[i])
	}

	// ========== 切片 ==========
	fmt.Println("\n--- 切片 (Slice) ---")

	// 切片声明
	var s1 []int              // nil 切片
	s2 := []int{1, 2, 3}      // 字面量
	s3 := make([]int, 5)      // 长度5，容量5
	s4 := make([]int, 3, 10)  // 长度3，容量10

	fmt.Printf("s1: %v (len=%d, cap=%d, nil=%t)\n", s1, len(s1), cap(s1), s1 == nil)
	fmt.Printf("s2: %v (len=%d, cap=%d)\n", s2, len(s2), cap(s2))
	fmt.Printf("s3: %v (len=%d, cap=%d)\n", s3, len(s3), cap(s3))
	fmt.Printf("s4: %v (len=%d, cap=%d)\n", s4, len(s4), cap(s4))

	// 从数组创建切片
	arr := [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	slice1 := arr[2:7]  // [2, 3, 4, 5, 6]
	slice2 := arr[:5]   // [0, 1, 2, 3, 4]
	slice3 := arr[5:]   // [5, 6, 7, 8, 9]
	slice4 := arr[:]    // 全部

	fmt.Printf("arr[2:7] = %v\n", slice1)
	fmt.Printf("arr[:5] = %v\n", slice2)
	fmt.Printf("arr[5:] = %v\n", slice3)
	fmt.Printf("arr[:] = %v\n", slice4)

	// 切片是引用类型，修改会影响底层数组
	slice1[0] = 100
	fmt.Printf("修改 slice1[0]=100 后，arr = %v\n", arr)

	// append 操作
	fmt.Println("\n--- append ---")
	s := []int{1, 2, 3}
	fmt.Printf("初始: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	s = append(s, 4)
	fmt.Printf("append 4: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	s = append(s, 5, 6, 7)
	fmt.Printf("append 5,6,7: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	// 合并切片
	s2_append := []int{100, 200}
	s = append(s, s2_append...)
	fmt.Printf("append 切片: %v (len=%d, cap=%d)\n", s, len(s), cap(s))

	// copy 操作
	fmt.Println("\n--- copy ---")
	src := []int{1, 2, 3, 4, 5}
	dst1 := make([]int, 3)
	n1 := copy(dst1, src)
	fmt.Printf("copy(dst1, src): 复制了 %d 个元素，dst1 = %v\n", n1, dst1)

	dst2 := make([]int, 10)
	n2 := copy(dst2, src)
	fmt.Printf("copy(dst2, src): 复制了 %d 个元素，dst2 = %v\n", n2, dst2)

	// 切片陷阱
	fmt.Println("\n--- 切片陷阱 ---")
	// 重新切片可能导致意外行为
	data := make([]int, 3, 10)
	data[0], data[1], data[2] = 1, 2, 3
	fmt.Printf("data: %v (len=%d, cap=%d)\n", data, len(data), cap(data))

	// 截取后 cap 还很大，append 可能覆盖底层数组
	sub := data[:2]
	fmt.Printf("sub: %v (len=%d, cap=%d)\n", sub, len(sub), cap(sub))

	// 常用切片操作
	fmt.Println("\n--- 常用操作 ---")

	// 删除元素（按索引）
	sl := []int{1, 2, 3, 4, 5}
	i := 2 // 删除索引2的元素
	sl = append(sl[:i], sl[i+1:]...)
	fmt.Printf("删除索引%d后: %v\n", i, sl)

	// 插入元素
	sl = []int{1, 2, 4, 5}
	val := 3
	pos := 2
	sl = append(sl[:pos], append([]int{val}, sl[pos:]...)...)
	fmt.Printf("在位置%d插入%d后: %v\n", pos, val, sl)

	// 反转切片
	nums := []int{1, 2, 3, 4, 5}
	for i, j := 0, len(nums)-1; i < j; i, j = i+1, j-1 {
		nums[i], nums[j] = nums[j], nums[i]
	}
	fmt.Printf("反转后: %v\n", nums)

	// 排序
	sort.Ints(nums)
	fmt.Printf("排序后: %v\n", nums)

	// 查找元素
	target := 3
	found := false
	for _, v := range nums {
		if v == target {
			found = true
			break
		}
	}
	fmt.Printf("查找%d: %v\n", target, found)
}
