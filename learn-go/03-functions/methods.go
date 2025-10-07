package main

import "fmt"

// 定义结构体
type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

// 1. 值接收者方法
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// 2. 指针接收者方法（可以修改结构体）
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// 3. 值接收者方法（不能修改原始结构体）
func (r Rectangle) ScaleValue(factor float64) Rectangle {
	return Rectangle{
		Width:  r.Width * factor,
		Height: r.Height * factor,
	}
}

// 4. 为 Circle 定义方法
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.Radius
}

// 5. 方法链
func (r *Rectangle) SetWidth(width float64) *Rectangle {
	r.Width = width
	return r
}

func (r *Rectangle) SetHeight(height float64) *Rectangle {
	r.Height = height
	return r
}

// 6. 类型别名和方法
type UserID int

func (id UserID) IsValid() bool {
	return id > 0
}

func (id UserID) String() string {
	return fmt.Sprintf("用户ID: %d", int(id))
}

// 7. 接口定义
type Shape interface {
	Area() float64
	Perimeter() float64
}

// 8. 接口方法
func PrintShapeInfo(s Shape) {
	fmt.Printf("面积: %.2f, 周长: %.2f\n", s.Area(), s.Perimeter())
}

// 9. 空接口（可以接受任何类型）
func PrintAny(value interface{}) {
	fmt.Printf("值: %v, 类型: %T\n", value, value)
}

// 10. 类型断言
func ProcessValue(value interface{}) {
	switch v := value.(type) {
	case int:
		fmt.Printf("整数: %d\n", v)
	case string:
		fmt.Printf("字符串: %s\n", v)
	case Rectangle:
		fmt.Printf("矩形: 宽=%.2f, 高=%.2f\n", v.Width, v.Height)
	default:
		fmt.Printf("未知类型: %T\n", v)
	}
}

func main() {
	// 创建结构体实例
	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 3}
	
	// 调用值接收者方法
	fmt.Printf("矩形面积: %.2f\n", rect.Area())
	fmt.Printf("矩形周长: %.2f\n", rect.Perimeter())
	fmt.Printf("圆形面积: %.2f\n", circle.Area())
	fmt.Printf("圆形周长: %.2f\n", circle.Perimeter())
	
	// 调用指针接收者方法
	fmt.Printf("缩放前: 宽=%.2f, 高=%.2f\n", rect.Width, rect.Height)
	rect.Scale(2.0)
	fmt.Printf("缩放后: 宽=%.2f, 高=%.2f\n", rect.Width, rect.Height)
	
	// 值接收者方法不会修改原始结构体
	rect2 := Rectangle{Width: 4, Height: 3}
	rect3 := rect2.ScaleValue(2.0)
	fmt.Printf("原始: 宽=%.2f, 高=%.2f\n", rect2.Width, rect2.Height)
	fmt.Printf("缩放后: 宽=%.2f, 高=%.2f\n", rect3.Width, rect3.Height)
	
	// 方法链
	newRect := &Rectangle{}
	newRect.SetWidth(8).SetHeight(6)
	fmt.Printf("方法链结果: 宽=%.2f, 高=%.2f\n", newRect.Width, newRect.Height)
	
	// 类型别名方法
	userID := UserID(123)
	fmt.Printf("用户ID有效: %t\n", userID.IsValid())
	fmt.Println(userID.String())
	
	// 接口使用
	fmt.Println("形状信息:")
	PrintShapeInfo(rect)
	PrintShapeInfo(circle)
	
	// 空接口
	PrintAny(42)
	PrintAny("Hello")
	PrintAny(rect)
	
	// 类型断言
	ProcessValue(100)
	ProcessValue("Go语言")
	ProcessValue(Rectangle{Width: 5, Height: 3})
	ProcessValue(3.14)
}
