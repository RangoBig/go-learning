package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"
)

// Person 定义一个人的结构体
type Person struct {
	Name    string
	Age     int
	Address string
}

// Student 学生结构体（带标签）
type Student struct {
	ID        int       `json:"id" db:"student_id"`     // JSON 和数据库标签
	Name      string    `json:"name" validate:"required"` // 验证标签
	Age       int       `json:"age,omitempty"`           // omitempty 为空时省略
	Score     float64   `json:"score"`
	IsActive  bool      `json:"is_active"`               // 蛇形命名
	CreatedAt time.Time `json:"created_at"`
	Hobbies   []string  `json:"hobbies,omitempty"`
	private   string    // 私有字段（小写开头）
}

// Employee 员工结构体（嵌套结构体）
type Employee struct {
	ID     int
	Name   string
	Email  string
	Salary float64
	Department
	ContactInfo
	JoinedAt time.Time
}

// Department 部门
type Department struct {
	DeptID   int
	DeptName string
	Location string
}

// ContactInfo 联系信息
type ContactInfo struct {
	Phone   string
	Address string
	ZipCode string
}

// Rectangle 矩形
type Rectangle struct {
	Width  float64
	Height float64
}

// Circle 圆形
type Circle struct {
	Radius float64
}

// Shape 接口（用于演示多态）
type Shape interface {
	Area() float64
	Perimeter() float64
}

func main() {
	fmt.Println("=== 第七章：结构体 ===")

	// 1. 基本结构体创建和使用
	fmt.Println("\n--- 基本结构体 ---")

	// 方式1：按顺序赋值
	p1 := Person{"张三", 25, "北京"}
	fmt.Printf("p1: %+v\n", p1)

	// 方式2：指定字段名（推荐，顺序无关）
	p2 := Person{
		Name:    "李四",
		Age:     30,
		Address: "上海",
	}
	fmt.Printf("p2: %+v\n", p2)

	// 方式3：零值初始化
	p3 := Person{}
	fmt.Printf("p3 (零值): %+v\n", p3)

	// 方式4：new 创建指针
	p4 := new(Person)
	p4.Name = "王五"
	p4.Age = 35
	fmt.Printf("p4 (指针): %+v\n", p4)

	// 访问和修改字段
	fmt.Println("\n--- 字段访问 ---")
	fmt.Printf("p1 的姓名: %s, 年龄: %d\n", p1.Name, p1.Age)
	p1.Age = 26 // 修改年龄
	fmt.Printf("修改后 p1 的年龄: %d\n", p1.Age)

	// 2. 结构体标签
	fmt.Println("\n--- 结构体标签 ---")

	student := Student{
		ID:        1,
		Name:      "小明",
		Age:       18,
		Score:     95.5,
		IsActive:  true,
		CreatedAt: time.Now(),
		Hobbies:   []string{"阅读", "编程", "篮球"},
	}

	// 使用反射读取标签
	t := reflect.TypeOf(student)
	fmt.Println("结构体标签信息:")
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Printf("  %s: json=%q\n", field.Name, field.Tag.Get("json"))
	}

	// JSON 序列化（使用标签）
	jsonData, _ := json.MarshalIndent(student, "", "  ")
	fmt.Printf("\nJSON 输出:\n%s\n", string(jsonData))

	// 3. 嵌套结构体
	fmt.Println("\n--- 嵌套结构体 ---")

	emp := Employee{
		ID:     1001,
		Name:   "张经理",
		Email:  "zhang@example.com",
		Salary: 25000,
		Department: Department{
			DeptID:   10,
			DeptName: "技术部",
			Location: "3号楼5层",
		},
		ContactInfo: ContactInfo{
			Phone:   "13800138000",
			Address: "北京市海淀区",
			ZipCode: "100080",
		},
		JoinedAt: time.Date(2020, 3, 15, 0, 0, 0, 0, time.Local),
	}

	fmt.Printf("员工信息:\n")
	fmt.Printf("  姓名: %s\n", emp.Name)
	fmt.Printf("  部门: %s (%s)\n", emp.Department.DeptName, emp.Department.Location)
	fmt.Printf("  电话: %s\n", emp.ContactInfo.Phone)
	fmt.Printf("  入职时间: %s\n", emp.JoinedAt.Format("2006-01-02"))

	// 4. 结构体方法
	fmt.Println("\n--- 结构体方法 ---")

	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 7}

	fmt.Printf("矩形: 宽=%.2f, 高=%.2f\n", rect.Width, rect.Height)
	fmt.Printf("  面积: %.2f\n", rect.Area())
	fmt.Printf("  周长: %.2f\n", rect.Perimeter())
	fmt.Printf("  是否是正方形: %t\n", rect.IsSquare())

	fmt.Printf("\n圆形: 半径=%.2f\n", circle.Radius)
	fmt.Printf("  面积: %.2f\n", circle.Area())
	fmt.Printf("  周长: %.2f\n", circle.Perimeter())

	// 5. 结构体与接口
	fmt.Println("\n--- 结构体与接口（多态） ---")

	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 5},
		Rectangle{Width: 6, Height: 6},
	}

	fmt.Println("形状列表:")
	for i, shape := range shapes {
		fmt.Printf("  [%d] 面积: %.2f, 周长: %.2f\n", i+1, shape.Area(), shape.Perimeter())
	}

	// 6. 结构体指针
	fmt.Println("\n--- 结构体指针 ---")

	p := &Person{Name: "指针测试", Age: 99}
	fmt.Printf("通过指针访问: %+v\n", p)
	fmt.Printf("Name: %s, Age: %d\n", p.Name, p.Age) // 自动解引用

	// 修改值
	p.Age = 100
	fmt.Printf("修改后: %+v\n", p)

	// 7. 结构体比较
	fmt.Println("\n--- 结构体比较 ---")

	a := Person{Name: "测试", Age: 20, Address: "北京"}
	b := Person{Name: "测试", Age: 20, Address: "北京"}
	c := Person{Name: "测试", Age: 21, Address: "北京"}

	fmt.Printf("a == b: %t\n", a == b)
	fmt.Printf("a == c: %t\n", a == c)

	// 包含切片/ map 的结构体不能直接比较
	type Complex struct {
		Name   string
		Scores []int
	}
	// x := Complex{Name: "test", Scores: []int{100}}
	// y := Complex{Name: "test", Scores: []int{100}}
	// fmt.Println(x == y) // 编译错误!

	// 8. 结构体嵌套技巧
	fmt.Println("\n--- 嵌入类型（类似继承） ---")

	// 匿名字段（嵌入）
	type Animal struct {
		Name string
		Age  int
	}

	type Dog struct {
		Animal      // 嵌入 Animal
		Breed string
	}

	dog := Dog{
		Animal: Animal{Name: "旺财", Age: 3},
		Breed:  "金毛",
	}

	fmt.Printf("狗狗信息:\n")
	fmt.Printf("  名字: %s\n", dog.Name)      // 直接访问嵌入字段
	fmt.Printf("  年龄: %d\n", dog.Age)       // 等价于 dog.Animal.Age
	fmt.Printf("  品种: %s\n", dog.Breed)

	fmt.Println("\n=== 第七章结束 ===")
}

// Rectangle 方法

// Area 计算矩形面积
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter 计算矩形周长
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// IsSquare 判断是否是正方形
func (r Rectangle) IsSquare() bool {
	return r.Width == r.Height
}

// Scale 按比例缩放矩形（修改原值，使用指针接收者）
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// Circle 方法

// Area 计算圆面积
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

// Perimeter 计算圆周长
func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.Radius
}
