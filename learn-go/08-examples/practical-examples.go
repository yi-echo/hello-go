package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// 1. 文件操作示例
func fileOperations() {
	fmt.Println("=== 文件操作示例 ===")
	
	// 写入文件
	content := "Hello, Go 文件操作!\n这是第二行内容。"
	err := ioutil.WriteFile("example.txt", []byte(content), 0644)
	if err != nil {
		log.Printf("写入文件失败: %v", err)
		return
	}
	fmt.Println("文件写入成功")
	
	// 读取文件
	data, err := ioutil.ReadFile("example.txt")
	if err != nil {
		log.Printf("读取文件失败: %v", err)
		return
	}
	fmt.Printf("文件内容: %s", string(data))
	
	// 检查文件是否存在
	if _, err := os.Stat("example.txt"); os.IsNotExist(err) {
		fmt.Println("文件不存在")
	} else {
		fmt.Println("文件存在")
	}
	
	// 删除文件
	err = os.Remove("example.txt")
	if err != nil {
		log.Printf("删除文件失败: %v", err)
	} else {
		fmt.Println("文件删除成功")
	}
}

// 2. JSON 处理示例
type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Active   bool   `json:"active"`
	CreateAt string `json:"create_at"`
}

func jsonOperations() {
	fmt.Println("\n=== JSON 处理示例 ===")
	
	// 创建用户数据
	user := User{
		ID:       1,
		Name:     "张三",
		Email:    "zhangsan@example.com",
		Active:   true,
		CreateAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	
	// 序列化为 JSON
	jsonData, err := json.Marshal(user)
	if err != nil {
		log.Printf("JSON 序列化失败: %v", err)
		return
	}
	fmt.Printf("JSON 数据: %s\n", string(jsonData))
	
	// 反序列化 JSON
	var newUser User
	err = json.Unmarshal(jsonData, &newUser)
	if err != nil {
		log.Printf("JSON 反序列化失败: %v", err)
		return
	}
	fmt.Printf("反序列化结果: %+v\n", newUser)
	
	// 处理 JSON 数组
	users := []User{
		{ID: 1, Name: "用户1", Email: "user1@example.com", Active: true},
		{ID: 2, Name: "用户2", Email: "user2@example.com", Active: false},
	}
	
	jsonArray, err := json.Marshal(users)
	if err != nil {
		log.Printf("JSON 数组序列化失败: %v", err)
		return
	}
	fmt.Printf("JSON 数组: %s\n", string(jsonArray))
}

// 3. HTTP 客户端示例
func httpClientExample() {
	fmt.Println("\n=== HTTP 客户端示例 ===")
	
	// 发送 GET 请求
	resp, err := http.Get("https://httpbin.org/get")
	if err != nil {
		log.Printf("HTTP 请求失败: %v", err)
		return
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("读取响应失败: %v", err)
		return
	}
	
	fmt.Printf("HTTP 响应状态: %s\n", resp.Status)
	fmt.Printf("响应内容长度: %d 字节\n", len(body))
}

// 4. HTTP 服务器示例
func httpServerExample() {
	fmt.Println("\n=== HTTP 服务器示例 ===")
	
	// 定义路由处理函数
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "欢迎访问 Go HTTP 服务器!")
	})
	
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			name = "世界"
		}
		fmt.Fprintf(w, "你好, %s!", name)
	})
	
	http.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"message": "这是一个 JSON 响应",
			"time":    time.Now().Format("2006-01-02 15:04:05"),
		}
		json.NewEncoder(w).Encode(response)
	})
	
	// 启动服务器（在 goroutine 中运行）
	go func() {
		fmt.Println("HTTP 服务器启动在 :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()
	
	// 等待服务器启动
	time.Sleep(1 * time.Second)
	
	// 测试服务器
	resp, err := http.Get("http://localhost:8080/hello?name=Go学习者")
	if err != nil {
		log.Printf("测试请求失败: %v", err)
		return
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("读取响应失败: %v", err)
		return
	}
	
	fmt.Printf("服务器响应: %s\n", string(body))
}

// 5. 字符串处理示例
func stringOperations() {
	fmt.Println("\n=== 字符串处理示例 ===")
	
	text := "  Hello, Go 字符串处理!  "
	
	// 基本字符串操作
	fmt.Printf("原始字符串: '%s'\n", text)
	fmt.Printf("去除空格: '%s'\n", strings.TrimSpace(text))
	fmt.Printf("转大写: '%s'\n", strings.ToUpper(text))
	fmt.Printf("转小写: '%s'\n", strings.ToLower(text))
	fmt.Printf("字符串长度: %d\n", len(text))
	
	// 字符串分割和连接
	words := strings.Fields(text)
	fmt.Printf("分割结果: %v\n", words)
	fmt.Printf("连接结果: '%s'\n", strings.Join(words, "-"))
	
	// 字符串替换
	replaced := strings.Replace(text, "Go", "Golang", -1)
	fmt.Printf("替换结果: '%s'\n", replaced)
	
	// 字符串包含检查
	fmt.Printf("包含'Go': %t\n", strings.Contains(text, "Go"))
	fmt.Printf("以'Hello'开头: %t\n", strings.HasPrefix(text, "Hello"))
	fmt.Printf("以'!'结尾: %t\n", strings.HasSuffix(text, "!"))
	
	// 字符串格式化
	name := "张三"
	age := 25
	formatted := fmt.Sprintf("姓名: %s, 年龄: %d", name, age)
	fmt.Printf("格式化字符串: %s\n", formatted)
}

// 6. 时间处理示例
func timeOperations() {
	fmt.Println("\n=== 时间处理示例 ===")
	
	// 当前时间
	now := time.Now()
	fmt.Printf("当前时间: %s\n", now.Format("2006-01-02 15:04:05"))
	fmt.Printf("Unix时间戳: %d\n", now.Unix())
	
	// 创建特定时间
	birthday := time.Date(1990, 5, 15, 10, 30, 0, 0, time.UTC)
	fmt.Printf("生日: %s\n", birthday.Format("2006-01-02 15:04:05"))
	
	// 时间计算
	duration := now.Sub(birthday)
	fmt.Printf("年龄: %.0f 天\n", duration.Hours()/24)
	
	// 时间格式化
	fmt.Printf("RFC3339格式: %s\n", now.Format(time.RFC3339))
	fmt.Printf("自定义格式: %s\n", now.Format("2006年01月02日 15:04:05"))
	
	// 时间解析
	timeStr := "2024-01-01 12:00:00"
	parsedTime, err := time.Parse("2006-01-02 15:04:05", timeStr)
	if err != nil {
		log.Printf("时间解析失败: %v", err)
		return
	}
	fmt.Printf("解析的时间: %s\n", parsedTime.Format("2006-01-02 15:04:05"))
}

// 7. 数字处理示例
func numberOperations() {
	fmt.Println("\n=== 数字处理示例 ===")
	
	// 字符串转数字
	str := "123"
	num, err := strconv.Atoi(str)
	if err != nil {
		log.Printf("字符串转数字失败: %v", err)
		return
	}
	fmt.Printf("字符串 '%s' 转数字: %d\n", str, num)
	
	// 数字转字符串
	numStr := strconv.Itoa(456)
	fmt.Printf("数字 456 转字符串: '%s'\n", numStr)
	
	// 浮点数转换
	floatStr := "3.14"
	floatNum, err := strconv.ParseFloat(floatStr, 64)
	if err != nil {
		log.Printf("字符串转浮点数失败: %v", err)
		return
	}
	fmt.Printf("字符串 '%s' 转浮点数: %.2f\n", floatStr, floatNum)
	
	// 进制转换
	decimal := 255
	fmt.Printf("十进制 %d 转二进制: %s\n", decimal, strconv.FormatInt(int64(decimal), 2))
	fmt.Printf("十进制 %d 转十六进制: %s\n", decimal, strconv.FormatInt(int64(decimal), 16))
}

// 8. 环境变量示例
func environmentVariables() {
	fmt.Println("\n=== 环境变量示例 ===")
	
	// 获取环境变量
	path := os.Getenv("PATH")
	fmt.Printf("PATH 环境变量: %s\n", path[:50]+"...") // 只显示前50个字符
	
	// 设置环境变量
	os.Setenv("MY_VAR", "Hello, Go!")
	myVar := os.Getenv("MY_VAR")
	fmt.Printf("MY_VAR: %s\n", myVar)
	
	// 获取所有环境变量
	envVars := os.Environ()
	fmt.Printf("环境变量数量: %d\n", len(envVars))
	
	// 查找特定环境变量
	for _, env := range envVars {
		if strings.HasPrefix(env, "GO") {
			fmt.Printf("Go 相关环境变量: %s\n", env)
		}
	}
}

// 9. 日志记录示例
func loggingExample() {
	fmt.Println("\n=== 日志记录示例 ===")
	
	// 基本日志
	log.Println("这是一条普通日志")
	log.Printf("这是一条格式化日志: %s", "Hello, Go!")
	
	// 错误日志
	log.Printf("错误日志: %v", fmt.Errorf("这是一个错误"))
	
	// 创建自定义日志
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Printf("无法创建日志文件: %v", err)
		return
	}
	defer file.Close()
	
	customLogger := log.New(file, "APP: ", log.LstdFlags|log.Lshortfile)
	customLogger.Println("这是写入文件的日志")
	
	// 清理日志文件
	os.Remove("app.log")
}

// 10. 综合示例：简单的文件管理器
type FileManager struct {
	BasePath string
}

func NewFileManager(basePath string) *FileManager {
	return &FileManager{BasePath: basePath}
}

func (fm *FileManager) ListFiles() ([]string, error) {
	files, err := ioutil.ReadDir(fm.BasePath)
	if err != nil {
		return nil, err
	}
	
	var fileNames []string
	for _, file := range files {
		fileNames = append(fileNames, file.Name())
	}
	return fileNames, nil
}

func (fm *FileManager) CreateFile(filename, content string) error {
	filePath := fm.BasePath + "/" + filename
	return ioutil.WriteFile(filePath, []byte(content), 0644)
}

func (fm *FileManager) ReadFile(filename string) (string, error) {
	filePath := fm.BasePath + "/" + filename
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func fileManagerExample() {
	fmt.Println("\n=== 文件管理器示例 ===")
	
	// 创建临时目录
	tempDir := "temp_files"
	os.MkdirAll(tempDir, 0755)
	defer os.RemoveAll(tempDir)
	
	// 创建文件管理器
	fm := NewFileManager(tempDir)
	
	// 创建文件
	err := fm.CreateFile("test.txt", "Hello, Go 文件管理器!")
	if err != nil {
		log.Printf("创建文件失败: %v", err)
		return
	}
	fmt.Println("文件创建成功")
	
	// 读取文件
	content, err := fm.ReadFile("test.txt")
	if err != nil {
		log.Printf("读取文件失败: %v", err)
		return
	}
	fmt.Printf("文件内容: %s\n", content)
	
	// 列出文件
	files, err := fm.ListFiles()
	if err != nil {
		log.Printf("列出文件失败: %v", err)
		return
	}
	fmt.Printf("文件列表: %v\n", files)
}

func main() {
	fmt.Println("=== Go 实用示例集合 ===\n")
	
	// 运行各种示例
	fileOperations()
	jsonOperations()
	httpClientExample()
	httpServerExample()
	stringOperations()
	timeOperations()
	numberOperations()
	environmentVariables()
	loggingExample()
	fileManagerExample()
	
	fmt.Println("\n=== 所有示例运行完成 ===")
}
