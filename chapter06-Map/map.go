package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("=== 第六章：Map ===")

	// 1. map 声明和初始化
	fmt.Println("\n--- 声明和初始化 ---")

	// nil map（不能直接使用，需要先 make）
	var nilMap map[string]int
	fmt.Printf("nil map: %v, nil=%t\n", nilMap, nilMap == nil)

	// 使用 make 创建
	m1 := make(map[string]int)
	m1["apple"] = 5
	m1["banana"] = 3
	fmt.Printf("m1: %v\n", m1)

	// 字面量初始化
	m2 := map[string]int{
		"one":   1,
		"two":   2,
		"three": 3,
	}
	fmt.Printf("m2: %v\n", m2)

	// 2. 基本操作
	fmt.Println("\n--- 基本操作 ---")

	scores := make(map[string]int)

	// 添加/修改
	scores["张三"] = 90
	scores["李四"] = 85
	scores["王五"] = 88
	fmt.Printf("添加后: %v\n", scores)

	// 读取
	fmt.Printf("张三的分数: %d\n", scores["张三"])

	// 判断键是否存在
	if score, ok := scores["赵六"]; ok {
		fmt.Printf("赵六的分数: %d\n", score)
	} else {
		fmt.Println("赵六不存在")
	}

	// 使用 ok-idiom 防止零值陷阱
	missingScore := scores["不存在"]
	fmt.Printf("不存在的键返回零值: %d\n", missingScore)

	// 安全获取
	if s, ok := scores["张三"]; ok {
		fmt.Printf("安全获取: %d\n", s)
	}

	// 删除
	delete(scores, "李四")
	fmt.Printf("删除李四后: %v\n", scores)

	// 删除不存在的键（不会报错）
	delete(scores, "不存在")

	// 3. 遍历
	fmt.Println("\n--- 遍历 ---")

	m := map[string]int{
		"c": 3,
		"a": 1,
		"b": 2,
	}

	fmt.Println("map 遍历顺序是随机的:")
	for k, v := range m {
		fmt.Printf("  %s: %d\n", k, v)
	}

	fmt.Println("再次遍历可能顺序不同:")
	for k, v := range m {
		fmt.Printf("  %s: %d\n", k, v)
	}

	// 只遍历键
	fmt.Print("所有键: ")
	for k := range m {
		fmt.Printf("%s ", k)
	}
	fmt.Println()

	// 只遍历值（使用 _ 忽略键）
	fmt.Print("所有值: ")
	for _, v := range m {
		fmt.Printf("%d ", v)
	}
	fmt.Println()

	// 有序遍历（按键排序）
	fmt.Println("有序遍历（按键）:")
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %s: %d\n", k, m[k])
	}

	// 4. map 作为函数参数
	fmt.Println("\n--- map 作为参数 ---")

	original := map[string]int{"a": 1, "b": 2}
	fmt.Printf("调用前: %v\n", original)
	modifyMap(original)
	fmt.Printf("调用后: %v (map 是引用类型，会改变原值)\n", original)

	// 5. 嵌套 map
	fmt.Println("\n--- 嵌套 map ---")

	students := map[string]map[string]int{
		"张三": {
			"数学": 90,
			"英语": 85,
		},
		"李四": {
			"数学": 88,
			"英语": 92,
		},
	}

	for name, scores := range students {
		fmt.Printf("%s:\n", name)
		for subject, score := range scores {
			fmt.Printf("  %s: %d\n", subject, score)
		}
	}

	// 安全访问嵌套 map
	if student, ok := students["王五"]; ok {
		fmt.Printf("王五: %v\n", student)
	} else {
		// 创建新条目
		students["王五"] = map[string]int{"数学": 100}
		fmt.Println("添加了王五")
	}

	// 6. 切片作为 map 的值
	fmt.Println("\n--- map 值为切片 ---")

	groups := map[string][]string{
		"水果":   {"苹果", "香蕉", "橙子"},
		"蔬菜":   {"白菜", "萝卜", "西红柿"},
		"肉类":   {"猪肉", "牛肉", "鸡肉"},
	}

	for category, items := range groups {
		fmt.Printf("%s: %v\n", category, items)
	}

	// 添加元素
	groups["水果"] = append(groups["水果"], "葡萄")
	fmt.Printf("添加后水果: %v\n", groups["水果"])

	// 7. 常见操作总结
	fmt.Println("\n--- 常用操作总结 ---")

	// 创建
	m := make(map[string]int)

	// 添加/修改
	m["a"] = 1

	// 读取
	v := m["a"]

	// 检查存在
	_, exists := m["a"]

	// 删除
	delete(m, "a")

	// 长度
	_ = len(m)

	fmt.Printf("变量占位: %v %v %v %v\n", m, v, exists, v)

	fmt.Println("\n=== 第六章结束 ===")
}

// modifyMap 修改 map（引用传递）
func modifyMap(m map[string]int) {
	m["newKey"] = 999
}
