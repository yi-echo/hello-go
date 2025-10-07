package main

import "fmt"

// 1. 基本函数定义
func greet(name string) {
	fmt.Printf("你好, %s!\n", name)
}

// 2. 带返回值的函数
func add(a, b int) int {
	return a + b
}

// 3. 多返回值函数（Go 的特色）
func divide(a, b int) (int, int) {
	quotient := a / b
	remainder := a % b
	return quotient, remainder
}

// 4. 命名返回值
func calculate(a, b int) (sum, product int) {
	sum = a + b
	product = a * b
	return // 裸返回，返回命名变量
}

// 5. 可变参数函数
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 6. 函数作为参数
func applyOperation(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

// 7. 函数作为返回值
func getOperation(op string) func(int, int) int {
	switch op {
	case "add":
		return func(a, b int) int { return a + b }
	case "multiply":
		return func(a, b int) int { return a * b }
	default:
		return func(a, b int) int { return a - b }
	}
}

// 8. 匿名函数
func demonstrateAnonymous() {
	// 立即执行的匿名函数
	result := func(x, y int) int {
		return x * y
	}(3, 4)
	fmt.Printf("匿名函数结果: %d\n", result)
	
	// 将匿名函数赋值给变量
	square := func(x int) int {
		return x * x
	}
	fmt.Printf("平方: %d\n", square(5))
}

// 9. 闭包
func createCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// 10. 递归函数
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

func main() {
	// 调用基本函数
	greet("Go 学习者")
	
	// 调用带返回值的函数
	result := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", result)
	
	// 调用多返回值函数
	quotient, remainder := divide(17, 5)
	fmt.Printf("17 ÷ 5 = %d 余 %d\n", quotient, remainder)
	
	// 调用命名返回值函数
	sum, product := calculate(4, 5)
	fmt.Printf("4 + 5 = %d, 4 × 5 = %d\n", sum, product)
	
	// 调用可变参数函数
	total := sum(1, 2, 3, 4, 5)
	fmt.Printf("1+2+3+4+5 = %d\n", total)
	
	// 函数作为参数
	addResult := applyOperation(10, 5, add)
	fmt.Printf("applyOperation(add): %d\n", addResult)
	
	multiplyResult := applyOperation(10, 5, func(a, b int) int {
		return a * b
	})
	fmt.Printf("applyOperation(multiply): %d\n", multiplyResult)
	
	// 函数作为返回值
	operation := getOperation("add")
	fmt.Printf("getOperation('add')(3, 4) = %d\n", operation(3, 4))
	
	// 匿名函数演示
	demonstrateAnonymous()
	
	// 闭包演示
	counter1 := createCounter()
	counter2 := createCounter()
	fmt.Printf("Counter1: %d, %d, %d\n", counter1(), counter1(), counter1())
	fmt.Printf("Counter2: %d, %d\n", counter2(), counter2())
	
	// 递归函数演示
	fact := factorial(5)
	fmt.Printf("5! = %d\n", fact)
}
