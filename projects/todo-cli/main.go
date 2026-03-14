package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Task 表示一个待办事项
type Task struct {
	ID        int
	Title     string
	Done      bool
	CreatedAt time.Time
}

// TaskManager 管理所有待办事项
type TaskManager struct {
	tasks  []Task
	nextID int
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks:  make([]Task, 0),
		nextID: 1,
	}
}

func (tm *TaskManager) Add(title string) {
	task := Task{
		ID:        tm.nextID,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}
	tm.tasks = append(tm.tasks, task)
	tm.nextID++
	fmt.Printf("✓ 已添加任务 #%d: %s\n", task.ID, task.Title)
}

func (tm *TaskManager) List() {
	if len(tm.tasks) == 0 {
		fmt.Println("暂无任务")
		return
	}

	fmt.Println("\n📋 任务列表")
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("%-4s %-30s %-8s\n", "ID", "任务", "状态")
	fmt.Println(strings.Repeat("-", 50))

	for _, task := range tm.tasks {
		status := "⏳ 待办"
		if task.Done {
			status = "✅ 完成"
		}
		fmt.Printf("%-4d %-30s %-8s\n", task.ID, task.Title, status)
	}
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("总计: %d 个任务\n\n", len(tm.tasks))
}

func (tm *TaskManager) Done(id int) {
	for i := range tm.tasks {
		if tm.tasks[i].ID == id {
			tm.tasks[i].Done = true
			fmt.Printf("✓ 任务 #%d 已完成\n", id)
			return
		}
	}
	fmt.Printf("✗ 未找到任务 #%d\n", id)
}

func (tm *TaskManager) Delete(id int) {
	for i := range tm.tasks {
		if tm.tasks[i].ID == id {
			// 删除切片元素
			tm.tasks = append(tm.tasks[:i], tm.tasks[i+1:]...)
			fmt.Printf("✓ 任务 #%d 已删除\n", id)
			return
		}
	}
	fmt.Printf("✗ 未找到任务 #%d\n", id)
}

func (tm *TaskManager) Clear() {
	tm.tasks = make([]Task, 0)
	tm.nextID = 1
	fmt.Println("✓ 所有任务已清除")
}

func printMenu() {
	fmt.Println("\n╔════════════════════════════════╗")
	fmt.Println("║      📝 TODO CLI 工具        ║")
	fmt.Println("╠════════════════════════════════╣")
	fmt.Println("║  1. 添加任务                   ║")
	fmt.Println("║  2. 查看列表                   ║")
	fmt.Println("║  3. 完成任务                   ║")
	fmt.Println("║  4. 删除任务                   ║")
	fmt.Println("║  5. 清除全部                   ║")
	fmt.Println("║  0. 退出                     ║")
	fmt.Println("╚════════════════════════════════╝")
	fmt.Print("请选择操作: ")
}

func main() {
	manager := NewTaskManager()
	reader := bufio.NewReader(os.Stdin)

	// 添加一些示例任务
	manager.Add("学习 Go 语言基础")
	manager.Add("完成课后练习")
	manager.Add("阅读官方文档")

	for {
		printMenu()
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		choice, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("请输入有效数字")
			continue
		}

		switch choice {
		case 1:
			fmt.Print("请输入任务内容: ")
			title, _ := reader.ReadString('\n')
			manager.Add(strings.TrimSpace(title))
		case 2:
			manager.List()
		case 3:
			fmt.Print("请输入要完成的任务 ID: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.Atoi(strings.TrimSpace(idStr))
			manager.Done(id)
		case 4:
			fmt.Print("请输入要删除的任务 ID: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.Atoi(strings.TrimSpace(idStr))
			manager.Delete(id)
		case 5:
			fmt.Print("确定要清除所有任务吗? (y/n): ")
			confirm, _ := reader.ReadString('\n')
			if strings.TrimSpace(confirm) == "y" {
				manager.Clear()
			}
		case 0:
			fmt.Println("再见！")
			return
		default:
			fmt.Println("无效选择")
		}
	}
}
