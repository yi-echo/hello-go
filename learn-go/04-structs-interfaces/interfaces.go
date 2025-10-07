package main

import (
	"fmt"
	"math"
)

// 1. 基本接口定义
type Shape interface {
	Area() float64
	Perimeter() float64
}

// 2. 实现接口的结构体
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// 3. 空接口（可以接受任何类型）
type Any interface{}

// 4. 接口组合
type Reader interface {
	Read([]byte) (int, error)
}

type Writer interface {
	Write([]byte) (int, error)
}

type ReadWriter interface {
	Reader
	Writer
}

// 5. 自定义类型实现接口
type Stringer interface {
	String() string
}

type ID int

func (id ID) String() string {
	return fmt.Sprintf("ID: %d", int(id))
}

// 6. 接口方法
func PrintShapeInfo(s Shape) {
	fmt.Printf("面积: %.2f, 周长: %.2f\n", s.Area(), s.Perimeter())
}

func PrintStringer(s Stringer) {
	fmt.Println(s.String())
}

// 7. 类型断言
func ProcessShape(s Shape) {
	// 类型断言
	if rect, ok := s.(Rectangle); ok {
		fmt.Printf("这是一个矩形: 宽=%.2f, 高=%.2f\n", rect.Width, rect.Height)
	} else if circle, ok := s.(Circle); ok {
		fmt.Printf("这是一个圆形: 半径=%.2f\n", circle.Radius)
	}
}

// 8. 类型开关
func DescribeShape(s Shape) {
	switch shape := s.(type) {
	case Rectangle:
		fmt.Printf("矩形: 宽=%.2f, 高=%.2f\n", shape.Width, shape.Height)
	case Circle:
		fmt.Printf("圆形: 半径=%.2f\n", shape.Radius)
	default:
		fmt.Println("未知形状")
	}
}

// 9. 接口切片
func CalculateTotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}

// 10. 接口作为返回值
func CreateShape(shapeType string, params ...float64) Shape {
	switch shapeType {
	case "rectangle":
		if len(params) >= 2 {
			return Rectangle{Width: params[0], Height: params[1]}
		}
	case "circle":
		if len(params) >= 1 {
			return Circle{Radius: params[0]}
		}
	}
	return nil
}

// 11. 接口嵌入
type Drawer interface {
	Draw()
}

type Colorful interface {
	SetColor(string)
}

type DrawableShape interface {
	Shape
	Drawer
	Colorful
}

// 12. 实现多个接口的结构体
type ColoredRectangle struct {
	Rectangle
	Color string
}

func (cr ColoredRectangle) Draw() {
	fmt.Printf("绘制一个%s的矩形\n", cr.Color)
}

func (cr *ColoredRectangle) SetColor(color string) {
	cr.Color = color
}

// 13. 接口的零值
func DemonstrateInterfaceZeroValue() {
	var s Shape
	fmt.Printf("接口零值: %v, 是否为nil: %t\n", s, s == nil)

	// 尝试调用方法会panic
	// s.Area() // 这会panic
}

// 14. 接口比较
func CompareInterfaces() {
	var s1, s2 Shape
	s1 = Rectangle{Width: 5, Height: 3}
	s2 = Rectangle{Width: 5, Height: 3}

	fmt.Printf("相同类型的接口比较: %t\n", s1 == s2)

	s2 = Circle{Radius: 2}
	// fmt.Printf("不同类型接口比较: %t\n", s1 == s2) // 这会panic
}

// 15. 接口的隐式实现
type File struct {
	Name string
}

func (f File) Write(data []byte) (int, error) {
	fmt.Printf("写入文件 %s: %s\n", f.Name, string(data))
	return len(data), nil
}

func main() {
	// 1. 基本接口使用
	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 3}

	fmt.Println("=== 基本接口使用 ===")
	PrintShapeInfo(rect)
	PrintShapeInfo(circle)

	// 2. 类型断言
	fmt.Println("\n=== 类型断言 ===")
	ProcessShape(rect)
	ProcessShape(circle)

	// 3. 类型开关
	fmt.Println("\n=== 类型开关 ===")
	DescribeShape(rect)
	DescribeShape(circle)

	// 4. 接口切片
	fmt.Println("\n=== 接口切片 ===")
	shapes := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 2},
		Rectangle{Width: 6, Height: 2},
	}
	totalArea := CalculateTotalArea(shapes)
	fmt.Printf("总面积: %.2f\n", totalArea)

	// 5. 接口作为返回值
	fmt.Println("\n=== 接口作为返回值 ===")
	shape1 := CreateShape("rectangle", 5, 3)
	shape2 := CreateShape("circle", 2)

	if shape1 != nil {
		PrintShapeInfo(shape1)
	}
	if shape2 != nil {
		PrintShapeInfo(shape2)
	}

	// 6. 自定义类型实现接口
	fmt.Println("\n=== 自定义类型实现接口 ===")
	userID := ID(12345)
	PrintStringer(userID)

	// 7. 实现多个接口
	fmt.Println("\n=== 实现多个接口 ===")
	coloredRect := &ColoredRectangle{
		Rectangle: Rectangle{Width: 8, Height: 4},
		Color:     "红色",
	}
	coloredRect.Draw()
	coloredRect.SetColor("蓝色")
	coloredRect.Draw()

	// 8. 隐式接口实现
	fmt.Println("\n=== 隐式接口实现 ===")
	var writer Writer = File{Name: "test.txt"}
	writer.Write([]byte("Hello, Go!"))

	// 9. 接口零值
	fmt.Println("\n=== 接口零值 ===")
	DemonstrateInterfaceZeroValue()

	// 10. 接口比较
	fmt.Println("\n=== 接口比较 ===")
	CompareInterfaces()

	// 11. 空接口
	fmt.Println("\n=== 空接口 ===")
	var any Any = 42
	fmt.Printf("空接口值: %v, 类型: %T\n", any, any)

	any = "Hello"
	fmt.Printf("空接口值: %v, 类型: %T\n", any, any)

	any = Rectangle{Width: 3, Height: 4}
	fmt.Printf("空接口值: %v, 类型: %T\n", any, any)
}
