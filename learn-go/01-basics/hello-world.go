package main

import "fmt"

// 这是 Go 语言的基础语法示例
func main() {
	// 1. 基本的 Hello World
	fmt.Println("Hello, Go 世界!")
	
	// 2. 变量声明和赋值
	var message string = "欢迎学习 Go 语言"
	fmt.Println(message)
	
	// 3. 短变量声明（Go 的特色语法）
	name := "Go 学习者"
	fmt.Println("你好,", name)
	
	// 4. 常量声明
	const version = "1.21"
	fmt.Println("Go 版本:", version)
	
	// 5. 多变量声明
	var (
		age    int    = 25
		city   string = "北京"
		active bool   = true
	)
	fmt.Printf("年龄: %d, 城市: %s, 活跃: %t\n", age, city, active)
	
	// 6. 类型推断
	pi := 3.14159  // 自动推断为 float64
	count := 42    // 自动推断为 int
	fmt.Printf("π = %.2f, 计数 = %d\n", pi, count)
}
