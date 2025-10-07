package main

import "fmt"

func main() {
	// 1. if-else 条件语句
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
	
	// 2. if 语句的短变量声明（Go 特色）
	if num := 10; num%2 == 0 {
		fmt.Printf("%d 是偶数\n", num)
	}
	
	// 3. switch 语句
	day := "周一"
	switch day {
	case "周一", "周二", "周三", "周四", "周五":
		fmt.Println("工作日")
	case "周六", "周日":
		fmt.Println("周末")
	default:
		fmt.Println("未知")
	}
	
	// 4. 无表达式的 switch（类似 if-else 链）
	hour := 14
	switch {
	case hour < 12:
		fmt.Println("上午")
	case hour < 18:
		fmt.Println("下午")
	default:
		fmt.Println("晚上")
	}
	
	// 5. for 循环
	fmt.Println("计数循环:")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()
	
	// 6. while 风格的循环
	fmt.Println("while 风格循环:")
	j := 1
	for j <= 3 {
		fmt.Printf("%d ", j)
		j++
	}
	fmt.Println()
	
	// 7. 无限循环（需要 break 退出）
	fmt.Println("无限循环示例:")
	k := 1
	for {
		if k > 3 {
			break
		}
		fmt.Printf("%d ", k)
		k++
	}
	fmt.Println()
	
	// 8. range 循环（遍历数组、切片、字符串等）
	fmt.Println("range 循环:")
	numbers := []int{10, 20, 30, 40, 50}
	for index, value := range numbers {
		fmt.Printf("索引 %d: 值 %d\n", index, value)
	}
	
	// 9. 只获取值，忽略索引
	fmt.Println("只获取值:")
	for _, value := range numbers {
		fmt.Printf("%d ", value)
	}
	fmt.Println()
	
	// 10. 只获取索引，忽略值
	fmt.Println("只获取索引:")
	for index := range numbers {
		fmt.Printf("%d ", index)
	}
	fmt.Println()
}
