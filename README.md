# Go 语言学习之旅 🚀

[![Go Version](https://img.shields.io/badge/Go-%3E%3D1.21-blue)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

> 本仓库记录了我的 Go 语言学习历程，从基础语法到并发编程，循序渐进掌握 Go 语言。

## 📋 目录

- [项目简介](#项目简介)
- [目录结构](#目录结构)
- [学习路线](#学习路线)
- [如何运行](#如何运行)
- [章节内容](#章节内容)
- [实战项目](#实战项目)
- [学习资源](#学习资源)
- [贡献](#贡献)

## 🎯 项目简介

本项目采用分章节学习的方式，每个章节包含：
- 📖 知识点讲解（代码注释详细）
- 💻 可运行的示例代码
- 📝 重要概念总结

适合：
- 🌱 Go 语言初学者
- 🔄 从其他语言转 Go 的开发者
- 📚 需要系统复习 Go 基础的人

## 📁 目录结构

```
go-learning/
├── main.go                          # 主入口，项目介绍
├── README.md                        # 本文件
├── go.mod                           # Go 模块定义
│
├── chapter01-基础语法/               # 第一章：基础语法
│   └── hello.go
├── chapter02-数据类型/               # 第二章：数据类型
│   └── types.go
├── chapter03-控制结构/               # 第三章：控制结构
│   └── control.go
├── chapter04-函数/                   # 第四章：函数
│   └── functions.go
├── chapter05-数组切片/               # 第五章：数组和切片
│   └── slice.go
├── chapter06-Map/                    # 第六章：Map
│   └── map.go
├── chapter07-结构体/                 # 第七章：结构体和方法
│   └── struct.go
├── chapter08-接口/                   # 第八章：接口
│   └── interface.go
├── chapter09-并发编程/               # 第九章：并发编程
│   └── goroutine.go
├── chapter10-标准库/                 # 第十章：标准库
│   └── stdlib.go
│
└── projects/                          # 实战项目
    ├── todo-cli/                      # 命令行待办事项
    │   └── main.go
    └── ...
```

## 🗺️ 学习路线

```
阶段一：基础（1-2周）
├── chapter01-基础语法
├── chapter02-数据类型
├── chapter03-控制结构
└── chapter04-函数

阶段二：数据结构（1-2周）
├── chapter05-数组切片
├── chapter06-Map
├── chapter07-结构体
└── chapter08-接口

阶段三：高级特性（1-2周）
├── chapter09-并发编程
├── chapter10-标准库
└── projects/实战项目

阶段四：工程化（持续）
├── 学习测试、性能优化
├── 阅读优秀开源项目
└── 参与实际项目开发
```

## 🚀 如何运行

### 环境要求

- Go 1.21 或更高版本
- 文本编辑器（推荐 VS Code + Go 插件 或 GoLand）

### 安装 Go

访问 [https://golang.org/dl/](https://golang.org/dl/) 下载对应系统的安装包。

验证安装：
```bash
go version
```

### 运行代码

```bash
# 1. 克隆仓库
git clone https://github.com/yourusername/go-learning.git
cd go-learning

# 2. 初始化 Go 模块（首次）
go mod init go-learning  # 如果 go.mod 不存在

# 3. 运行主程序
go run main.go

# 4. 运行特定章节
go run chapter01-基础语法/hello.go
go run chapter05-数组切片/slice.go

# 5. 运行实战项目
cd projects/todo-cli
go run main.go
```

### 在 IDE 中运行

**VS Code:**
1. 安装 Go 扩展
2. 打开项目文件夹
3. 点击代码右上角的 "Run" 按钮

**GoLand:**
1. 打开项目
2. 右键点击 main.go
3. 选择 "Run 'go build'"

## 📖 章节内容

### Chapter 01 - 基础语法
- 变量声明（var、短声明）
- 常量与 iota
- 零值概念

### Chapter 02 - 数据类型
- 整型、浮点型、布尔型
- 字符串操作
- 类型转换
- byte 和 rune

### Chapter 03 - 控制结构
- if/else 语句
- for 循环（多种方式）
- range 遍历
- switch 语句

### Chapter 04 - 函数
- 函数定义、参数、返回值
- 多返回值和命名返回值
- 变长参数
- 函数作为参数和返回值
- 闭包
- 递归
- defer 语句

### Chapter 05 - 数组切片
- 数组（值类型）
- 切片（引用类型）
- make 和字面量创建
- append 和 copy
- 切片操作技巧

### Chapter 06 - Map
- map 的创建和初始化
- 增删改查操作
- 遍历和排序
- 嵌套 map

### Chapter 07 - 结构体
- struct 定义
- 嵌套结构体
- 方法（值/指针接收者）
- 标签和反射

### Chapter 08 - 接口
- interface 定义
- 隐式实现
- 空接口
- 类型断言和类型开关

### Chapter 09 - 并发编程
- Goroutine
- Channel（有缓冲/无缓冲）
- select 多路复用
- sync 包（Mutex、WaitGroup等）
- 原子操作

### Chapter 10 - 标准库
- fmt、os、io
- strings、strconv
- time、math
- net/http
- encoding/json

## 🛠️ 实战项目

### 1. TODO CLI（已完成）
命令行待办事项管理工具

功能：
- ✅ 添加/查看/完成任务
- ✅ 删除/清除任务
- ✅ 数据保存在内存中

扩展思路：
- 添加 JSON 文件持久化
- 添加截止日期和优先级
- 添加分类标签

## 📚 学习资源

### 官方资源
- [Go 官方文档](https://golang.org/doc/)
- [A Tour of Go](https://tour.golang.org/) - 交互式教程
- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go by Example](https://gobyexample.com/)

### 中文资源
- [Go 语言圣经](https://books.studygolang.com/gopl-zh/)
- [Go 语言高级编程](https://books.studygolang.com/advanced-go-programming-book/)
- [地鼠文档](https://topgoer.cn/)

### 社区
- [Go 中国社区](https://gocn.vip/)
- [Go 语言中文网](https://studygolang.com/)

## 🤝 贡献

欢迎提交 Issue 或 Pull Request 来改进这个项目！

改进方向：
- 添加更多示例代码
- 补充单元测试
- 添加更多实战项目
- 改进文档

## 📝 License

本项目采用 [MIT License](LICENSE) 开源。

## 🌟 学习建议

1. **循序渐进**：按章节顺序学习，不要跳过基础
2. **多写代码**：看代码不如写代码，自己实现一遍印象更深
3. **理解原理**：不只是会用，还要理解底层原理
4. **查阅文档**：学会看官方文档解决问题
5. **做项目**：学完基础后，尝试完成实战项目
6. **阅读源码**：阅读标准库和优秀开源项目的源码

---

祝学习愉快！🎉

如果有问题，欢迎在 Issues 区讨论。
