package main

import "fmt"

// 1. 基本结构体定义
type Person struct {
	Name string
	Age  int
	City string
}

// 2. 嵌套结构体
type Address struct {
	Street string
	City   string
	Zip    string
}

type Employee struct {
	Person        // 匿名字段（嵌入）
	Address       // 匿名字段（嵌入）
	ID       int
	Salary   float64
}

// 3. 带标签的结构体（用于JSON、数据库等）
type User struct {
	ID       int    `json:"id" db:"user_id"`
	Username string `json:"username" db:"username"`
	Email    string `json:"email" db:"email"`
	Active   bool   `json:"active" db:"is_active"`
}

// 4. 私有字段（小写字母开头）
type BankAccount struct {
	AccountNumber string
	Balance      float64
	owner        string // 私有字段
}

// 5. 结构体方法
func (p Person) Introduce() string {
	// 使用fmt.Sprintf格式化字符串，并返回结果
	return fmt.Sprintf("你好，我是%s，今年%d岁，来自%s", p.Name, p.Age, p.City)
}

func (p *Person) HaveBirthday() {
	p.Age++
}

func (e Employee) GetFullInfo() string {
	return fmt.Sprintf("员工: %s, 年龄: %d, 城市: %s, 地址: %s, 工资: %.2f",
		e.Name, e.Age, e.City, e.Street, e.Salary)
}

// 6. 构造函数模式
func NewPerson(name string, age int, city string) *Person {
	return &Person{
		Name: name,
		Age:  age,
		City: city,
	}
}

func NewEmployee(name string, age int, city string, id int, salary float64) *Employee {
	return &Employee{
		Person: Person{
			Name: name,
			Age:  age,
			City: city,
		},
		ID:     id,
		Salary: salary,
	}
}

// 7. 结构体比较
type Point struct {
	X, Y int
}

// 8. 结构体切片
type Team struct {
	Name    string
	Members []Person
}

func (t Team) AddMember(person Person) {
	t.Members = append(t.Members, person)
}

func (t Team) GetMemberCount() int {
	return len(t.Members)
}

// 9. 方法接收者选择（值 vs 指针）
type Counter struct {
	Value int
}

// 值接收者 - 不会修改原始值
func (c Counter) IncrementValue() Counter {
	return Counter{Value: c.Value + 1}
}

// 指针接收者 - 会修改原始值
func (c *Counter) IncrementPointer() {
	c.Value++
}

// 10. 结构体组合
type Engine struct {
	Power int
	Type  string
}

type Car struct {
	Brand string
	Model string
	Engine
}

func (c Car) Start() string {
	return fmt.Sprintf("%s %s 启动了，发动机功率: %d马力", c.Brand, c.Model, c.Power)
}

func main() {
	// 1. 创建结构体实例
	person1 := Person{
		Name: "张三",
		Age:  25,
		City: "北京",
	}
	fmt.Println("基本结构体:", person1)
	
	// 2. 使用构造函数
	person2 := NewPerson("李四", 30, "上海")
	fmt.Println("构造函数创建:", person2.Introduce())
	
	// 3. 嵌套结构体
	employee := Employee{
		Person: Person{
			Name: "王五",
			Age:  28,
			City: "深圳",
		},
		Address: Address{
			Street: "科技路123号",
			City:   "深圳",
			Zip:    "518000",
		},
		ID:     1001,
		Salary: 15000.0,
	}
	fmt.Println("员工信息:", employee.GetFullInfo())
	
	// 4. 嵌入字段访问
	fmt.Printf("员工姓名: %s\n", employee.Name)        // 直接访问嵌入字段
	fmt.Printf("员工地址: %s\n", employee.Street)      // 直接访问嵌入字段
	
	// 5. 指针接收者方法
	person2.HaveBirthday()
	fmt.Printf("过生日后: %s\n", person2.Introduce())
	
	// 6. 结构体比较
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	p3 := Point{X: 2, Y: 3}
	
	fmt.Printf("p1 == p2: %t\n", p1 == p2) // true
	fmt.Printf("p1 == p3: %t\n", p1 == p3) // false
	
	// 7. 值接收者 vs 指针接收者
	counter := Counter{Value: 0}
	
	// 值接收者不会修改原始值
	newCounter := counter.IncrementValue()
	fmt.Printf("原值: %d, 新值: %d\n", counter.Value, newCounter.Value)
	
	// 指针接收者会修改原始值
	counter.IncrementPointer()
	fmt.Printf("指针方法后: %d\n", counter.Value)
	
	// 8. 结构体组合
	car := Car{
		Brand: "丰田",
		Model: "凯美瑞",
		Engine: Engine{
			Power: 200,
			Type:  "V6",
		},
	}
	fmt.Println(car.Start())
	
	// 9. 结构体切片
	team := Team{
		Name: "开发团队",
		Members: []Person{
			{Name: "开发者1", Age: 25, City: "北京"},
			{Name: "开发者2", Age: 30, City: "上海"},
		},
	}
	fmt.Printf("团队: %s, 成员数量: %d\n", team.Name, team.GetMemberCount())
	
	// 10. 结构体指针
	personPtr := &Person{Name: "赵六", Age: 35, City: "广州"}
	fmt.Printf("指针访问: %s\n", personPtr.Introduce())
	
	// 修改指针指向的结构体
	personPtr.Age = 36
	fmt.Printf("修改后: %s\n", personPtr.Introduce())
}
