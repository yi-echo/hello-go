package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 1. 标准库包使用示例
func standardLibraryExample() {
	fmt.Println("=== 标准库包使用示例 ===")
	
	// math 包
	fmt.Printf("π = %.2f\n", math.Pi)
	fmt.Printf("√16 = %.2f\n", math.Sqrt(16))
	fmt.Printf("2^3 = %.0f\n", math.Pow(2, 3))
	
	// strings 包
	text := "  Hello, Go World!  "
	fmt.Printf("原始: '%s'\n", text)
	fmt.Printf("去空格: '%s'\n", strings.TrimSpace(text))
	fmt.Printf("转大写: '%s'\n", strings.ToUpper(text))
	fmt.Printf("包含'Go': %t\n", strings.Contains(text, "Go"))
	
	// time 包
	now := time.Now()
	fmt.Printf("当前时间: %s\n", now.Format("2006-01-02 15:04:05"))
	fmt.Printf("Unix时间戳: %d\n", now.Unix())
	
	// rand 包
	rand.Seed(time.Now().UnixNano())
	fmt.Printf("随机数: %d\n", rand.Intn(100))
	
	// os 包
	fmt.Printf("当前工作目录: %s\n", getCurrentDir())
	fmt.Printf("环境变量PATH: %s\n", os.Getenv("PATH"))
}

// 2. 自定义包结构示例
func getCurrentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return "无法获取当前目录"
	}
	return dir
}

// 3. 包初始化函数示例
func init() {
	fmt.Println("包初始化函数执行")
}

// 4. 包级别变量
var (
	PackageName = "learn-go"
	Version     = "1.0.0"
	Author      = "Go学习者"
)

// 5. 包级别常量
const (
	MaxRetries = 3
	Timeout    = 30 * time.Second
)

// 6. 包级别函数
func GetPackageInfo() string {
	return fmt.Sprintf("包名: %s, 版本: %s, 作者: %s", PackageName, Version, Author)
}

// 7. 文件路径操作示例
func filePathExample() {
	fmt.Println("\n=== 文件路径操作示例 ===")
	
	path := "/Users/username/Documents/file.txt"
	
	fmt.Printf("原始路径: %s\n", path)
	fmt.Printf("目录: %s\n", filepath.Dir(path))
	fmt.Printf("文件名: %s\n", filepath.Base(path))
	fmt.Printf("扩展名: %s\n", filepath.Ext(path))
	fmt.Printf("无扩展名: %s\n", strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
	
	// 路径拼接
	newPath := filepath.Join("/Users", "username", "Documents", "newfile.txt")
	fmt.Printf("拼接路径: %s\n", newPath)
}

// 8. 包导入别名示例
func importAliasExample() {
	fmt.Println("\n=== 包导入别名示例 ===")
	
	// 在实际代码中，你可以这样导入包：
	// import (
	//     "fmt"
	//     "math/rand"
	//     r "math/rand"  // 别名
	//     _ "image/png"  // 匿名导入
	// )
	
	fmt.Println("包导入别名示例完成")
}

// 9. 包可见性示例
func visibilityExample() {
	fmt.Println("\n=== 包可见性示例 ===")
	
	// 大写字母开头的标识符是公开的（可被其他包访问）
	// 小写字母开头的标识符是私有的（只能在当前包内访问）
	
	fmt.Println("公开函数: GetPackageInfo()")
	fmt.Println("私有函数: getCurrentDir()")
	fmt.Println("公开变量: PackageName")
	fmt.Println("私有变量: 无（都在函数内部）")
}

// 10. 包依赖管理示例
func dependencyExample() {
	fmt.Println("\n=== 包依赖管理示例 ===")
	
	fmt.Println("Go 模块管理:")
	fmt.Println("1. go mod init <module-name>  - 初始化模块")
	fmt.Println("2. go mod tidy                - 整理依赖")
	fmt.Println("3. go get <package>           - 添加依赖")
	fmt.Println("4. go mod download            - 下载依赖")
	fmt.Println("5. go mod verify              - 验证依赖")
}

// 11. 包测试示例
func packageTestExample() {
	fmt.Println("\n=== 包测试示例 ===")
	
	fmt.Println("测试文件命名规则:")
	fmt.Println("- 测试文件以 _test.go 结尾")
	fmt.Println("- 测试函数以 Test 开头")
	fmt.Println("- 基准测试函数以 Benchmark 开头")
	fmt.Println("- 示例函数以 Example 开头")
	
	// 示例测试函数
	fmt.Println("示例测试函数:")
	fmt.Println("func TestAdd(t *testing.T) { ... }")
	fmt.Println("func BenchmarkAdd(b *testing.B) { ... }")
	fmt.Println("func ExampleAdd() { ... }")
}

// 12. 包文档示例
func packageDocumentationExample() {
	fmt.Println("\n=== 包文档示例 ===")
	
	fmt.Println("包文档规则:")
	fmt.Println("1. 包注释应该以包名开头")
	fmt.Println("2. 公开函数应该有注释")
	fmt.Println("3. 注释应该以函数名开头")
	fmt.Println("4. 使用 godoc 生成文档")
	
	// 示例注释格式
	fmt.Println("\n示例注释格式:")
	fmt.Println("// Package example 提供示例功能")
	fmt.Println("//")
	fmt.Println("// Add 函数将两个整数相加")
	fmt.Println("// 返回相加的结果")
	fmt.Println("func Add(a, b int) int { ... }")
}

// 13. 包版本管理示例
func versionManagementExample() {
	fmt.Println("\n=== 包版本管理示例 ===")
	
	fmt.Println("版本管理:")
	fmt.Println("1. 语义化版本: v1.2.3")
	fmt.Println("2. 主版本号: 不兼容的API修改")
	fmt.Println("3. 次版本号: 向下兼容的功能性新增")
	fmt.Println("4. 修订号: 向下兼容的问题修正")
	
	fmt.Println("\n版本标签:")
	fmt.Println("- v1.0.0: 初始版本")
	fmt.Println("- v1.1.0: 新功能")
	fmt.Println("- v1.1.1: 错误修复")
	fmt.Println("- v2.0.0: 重大更新")
}

// 14. 包构建示例
func buildExample() {
	fmt.Println("\n=== 包构建示例 ===")
	
	fmt.Println("构建命令:")
	fmt.Println("1. go build        - 构建包")
	fmt.Println("2. go run          - 运行包")
	fmt.Println("3. go install      - 安装包")
	fmt.Println("4. go clean        - 清理构建文件")
	fmt.Println("5. go test         - 运行测试")
	fmt.Println("6. go fmt          - 格式化代码")
	fmt.Println("7. go vet          - 静态分析")
}

func main() {
	fmt.Println("=== Go 包管理学习示例 ===\n")
	
	// 执行各种示例
	standardLibraryExample()
	filePathExample()
	importAliasExample()
	visibilityExample()
	dependencyExample()
	packageTestExample()
	packageDocumentationExample()
	versionManagementExample()
	buildExample()
	
	// 显示包信息
	fmt.Println("\n=== 包信息 ===")
	fmt.Println(GetPackageInfo())
	fmt.Printf("最大重试次数: %d\n", MaxRetries)
	fmt.Printf("超时时间: %v\n", Timeout)
}
