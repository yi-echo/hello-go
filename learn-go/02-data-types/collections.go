package main

import "fmt"

func main() {
	// 1. 数组 (Array)
	var numbers [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Printf("数组: %v\n", numbers)
	fmt.Printf("数组长度: %d\n", len(numbers))
	fmt.Printf("第一个元素: %d\n", numbers[0])
	
	// 数组的零值
	var emptyArray [3]int
	fmt.Printf("空数组: %v\n", emptyArray)
	
	// 2. 切片 (Slice) - Go 中更常用的动态数组
	// 创建切片
	var fruits []string = []string{"苹果", "香蕉", "橙子"}
	fmt.Printf("切片: %v\n", fruits)
	
	// 使用 make 创建切片
	scores := make([]int, 3, 5)  // 长度3，容量5
	scores[0] = 85
	scores[1] = 92
	scores[2] = 78
	fmt.Printf("make切片: %v, 长度: %d, 容量: %d\n", scores, len(scores), cap(scores))
	
	// 切片操作
	numbers2 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Printf("原切片: %v\n", numbers2)
	fmt.Printf("切片[2:5]: %v\n", numbers2[2:5])  // 从索引2到5（不包含5）
	fmt.Printf("切片[:3]: %v\n", numbers2[:3])    // 从开始到索引3
	fmt.Printf("切片[7:]: %v\n", numbers2[7:])    // 从索引7到结束
	
	// 添加元素到切片
	fruits = append(fruits, "葡萄")
	fruits = append(fruits, "草莓", "蓝莓")
	fmt.Printf("添加元素后: %v\n", fruits)
	
	// 3. 映射 (Map)
	// 创建映射
	ages := make(map[string]int)
	ages["张三"] = 25
	ages["李四"] = 30
	ages["王五"] = 28
	fmt.Printf("映射: %v\n", ages)
	
	// 字面量创建映射
	colors := map[string]string{
		"red":   "红色",
		"blue":  "蓝色",
		"green": "绿色",
	}
	fmt.Printf("颜色映射: %v\n", colors)
	
	// 访问映射元素
	fmt.Printf("张三的年龄: %d\n", ages["张三"])
	
	// 检查键是否存在
	if age, exists := ages["赵六"]; exists {
		fmt.Printf("赵六的年龄: %d\n", age)
	} else {
		fmt.Println("赵六不在映射中")
	}
	
	// 删除映射元素
	delete(ages, "王五")
	fmt.Printf("删除王五后: %v\n", ages)
	
	// 4. 结构体 (Struct) - 自定义类型
	type Person struct {
		Name string
		Age  int
		City string
	}
	
	// 创建结构体实例
	person1 := Person{
		Name: "小明",
		Age:  25,
		City: "北京",
	}
	fmt.Printf("结构体: %+v\n", person1)
	
	// 访问结构体字段
	fmt.Printf("姓名: %s, 年龄: %d, 城市: %s\n", person1.Name, person1.Age, person1.City)
	
	// 5. 指针
	x := 42
	ptr := &x  // 获取 x 的地址
	fmt.Printf("x 的值: %d\n", x)
	fmt.Printf("x 的地址: %p\n", ptr)
	fmt.Printf("指针指向的值: %d\n", *ptr)
	
	// 通过指针修改值
	*ptr = 100
	fmt.Printf("修改后 x 的值: %d\n", x)
}
