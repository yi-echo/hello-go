package main

import "fmt"

func main() {
	// 1. 基本数据类型
	
	// 布尔类型
	var isActive bool = true
	var isComplete bool = false
	fmt.Printf("布尔类型: %t, %t\n", isActive, isComplete)
	
	// 整数类型
	var age int = 25           // int (32位或64位，取决于平台)
	var count int8 = 100       // 8位整数 (-128 到 127)
	var bigNum int64 = 9223372036854775807  // 64位整数
	var unsigned uint = 42     // 无符号整数
	fmt.Printf("整数类型: %d, %d, %d, %d\n", age, count, bigNum, unsigned)
	
	// 浮点数类型
	var price float32 = 19.99
	var pi float64 = 3.14159265359
	fmt.Printf("浮点数类型: %.2f, %.10f\n", price, pi)
	
	// 字符串类型
	var name string = "Go 学习者"
	var message string = `这是一个
多行字符串
示例`
	fmt.Printf("字符串: %s\n", name)
	fmt.Printf("多行字符串:\n%s\n", message)
	
	// 2. 零值（Zero Values）
	// Go 中所有类型都有零值
	var defaultInt int
	var defaultFloat float64
	var defaultBool bool
	var defaultString string
	fmt.Printf("零值 - int: %d, float64: %f, bool: %t, string: '%s'\n", 
		defaultInt, defaultFloat, defaultBool, defaultString)
	
	// 3. 类型转换
	var a int = 42
	var b float64 = float64(a)  // 显式类型转换
	var c int = int(b)
	fmt.Printf("类型转换: %d -> %.1f -> %d\n", a, b, c)
	
	// 4. 常量
	const (
		StatusOK    = 200
		StatusError = 500
		AppName     = "Go学习应用"
	)
	fmt.Printf("常量: %d, %d, %s\n", StatusOK, StatusError, AppName)
	
	// 5. iota（常量生成器）
	const (
		Sunday = iota    // 0
		Monday           // 1
		Tuesday          // 2
		Wednesday        // 3
		Thursday         // 4
		Friday           // 5
		Saturday         // 6
	)
	fmt.Printf("星期: 周日=%d, 周一=%d, 周二=%d\n", Sunday, Monday, Tuesday)
}
