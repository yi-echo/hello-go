package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// 1. 基本错误处理
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为零")
	}
	return a / b, nil
}

// 2. 自定义错误类型
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("字段 '%s' 验证失败: %s", e.Field, e.Message)
}

// 3. 使用自定义错误
func validateUser(name, email string) error {
	if name == "" {
		return ValidationError{
			Field:   "name",
			Message: "姓名不能为空",
		}
	}
	
	if email == "" {
		return ValidationError{
			Field:   "email",
			Message: "邮箱不能为空",
		}
	}
	
	return nil
}

// 4. 错误包装 (Error Wrapping)
func processFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("无法打开文件 %s: %w", filename, err)
	}
	defer file.Close()
	
	// 模拟处理文件
	return nil
}

// 5. 错误检查和解包
func checkError() {
	err := processFile("nonexistent.txt")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		
		// 检查是否是特定类型的错误
		var validationErr ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("验证错误: %s\n", validationErr.Field)
		}
		
		// 检查是否是特定错误
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("文件不存在")
		}
	}
}

// 6. 多错误处理
func processMultipleOperations() []error {
	var errs []error
	
	// 操作1
	if err := validateUser("", "test@example.com"); err != nil {
		errs = append(errs, err)
	}
	
	// 操作2
	if err := validateUser("John", ""); err != nil {
		errs = append(errs, err)
	}
	
	// 操作3
	if err := validateUser("Jane", "invalid-email"); err != nil {
		errs = append(errs, err)
	}
	
	return errs
}

// 7. 错误恢复 (Panic 和 Recover)
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("发生panic: %v", r)
		}
	}()
	
	if b == 0 {
		panic("除数不能为零")
	}
	
	result = a / b
	return result, nil
}

// 8. 链式错误处理
func step1() error {
	return errors.New("步骤1失败")
}

func step2() error {
	if err := step1(); err != nil {
		return fmt.Errorf("步骤2调用步骤1失败: %w", err)
	}
	return nil
}

func step3() error {
	if err := step2(); err != nil {
		return fmt.Errorf("步骤3调用步骤2失败: %w", err)
	}
	return nil
}

// 9. 错误重试
func retryOperation(operation func() error, maxRetries int) error {
	var lastErr error
	
	for i := 0; i <= maxRetries; i++ {
		if err := operation(); err != nil {
			lastErr = err
			if i < maxRetries {
				fmt.Printf("尝试 %d 失败，重试中...\n", i+1)
				continue
			}
		} else {
			return nil
		}
	}
	
	return fmt.Errorf("重试 %d 次后仍然失败: %w", maxRetries, lastErr)
}

// 10. 错误日志记录
func logError(err error, context string) {
	if err != nil {
		fmt.Printf("[ERROR] %s: %v\n", context, err)
	}
}

// 11. 优雅的错误处理模式
func processData(data string) (string, error) {
	if data == "" {
		return "", ValidationError{
			Field:   "data",
			Message: "数据不能为空",
		}
	}
	
	// 模拟数据处理
	if len(data) < 3 {
		return "", ValidationError{
			Field:   "data",
			Message: "数据长度至少为3",
		}
	}
	
	return fmt.Sprintf("处理后的数据: %s", data), nil
}

// 12. 错误聚合
type MultiError struct {
	Errors []error
}

func (me MultiError) Error() string {
	if len(me.Errors) == 0 {
		return "没有错误"
	}
	
	msg := "多个错误:\n"
	for i, err := range me.Errors {
		msg += fmt.Sprintf("  %d. %v\n", i+1, err)
	}
	return msg
}

func (me *MultiError) Add(err error) {
	if err != nil {
		me.Errors = append(me.Errors, err)
	}
}

func (me MultiError) HasErrors() bool {
	return len(me.Errors) > 0
}

func main() {
	fmt.Println("=== Go 错误处理示例 ===\n")
	
	// 1. 基本错误处理
	fmt.Println("1. 基本错误处理:")
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}
	
	result, err = divide(10, 0)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	}
	
	// 2. 自定义错误
	fmt.Println("\n2. 自定义错误:")
	err = validateUser("", "test@example.com")
	if err != nil {
		fmt.Printf("验证错误: %v\n", err)
	}
	
	// 3. 错误包装
	fmt.Println("\n3. 错误包装:")
	checkError()
	
	// 4. 多错误处理
	fmt.Println("\n4. 多错误处理:")
	errs := processMultipleOperations()
	if len(errs) > 0 {
		fmt.Printf("发现 %d 个错误:\n", len(errs))
		for i, err := range errs {
			fmt.Printf("  %d. %v\n", i+1, err)
		}
	}
	
	// 5. Panic 和 Recover
	fmt.Println("\n5. Panic 和 Recover:")
	result, err = safeDivide(10, 0)
	if err != nil {
		fmt.Printf("安全除法错误: %v\n", err)
	} else {
		fmt.Printf("安全除法结果: %d\n", result)
	}
	
	// 6. 链式错误处理
	fmt.Println("\n6. 链式错误处理:")
	err = step3()
	if err != nil {
		fmt.Printf("链式错误: %v\n", err)
	}
	
	// 7. 错误重试
	fmt.Println("\n7. 错误重试:")
	attempt := 0
	err = retryOperation(func() error {
		attempt++
		if attempt < 3 {
			return errors.New("模拟失败")
		}
		return nil
	}, 3)
	
	if err != nil {
		fmt.Printf("重试失败: %v\n", err)
	} else {
		fmt.Printf("重试成功，尝试了 %d 次\n", attempt)
	}
	
	// 8. 错误日志记录
	fmt.Println("\n8. 错误日志记录:")
	logError(errors.New("这是一个测试错误"), "测试操作")
	
	// 9. 优雅的错误处理
	fmt.Println("\n9. 优雅的错误处理:")
	processed, err := processData("")
	if err != nil {
		fmt.Printf("处理失败: %v\n", err)
	} else {
		fmt.Printf("处理成功: %s\n", processed)
	}
	
	processed, err = processData("ab")
	if err != nil {
		fmt.Printf("处理失败: %v\n", err)
	} else {
		fmt.Printf("处理成功: %s\n", processed)
	}
	
	processed, err = processData("hello")
	if err != nil {
		fmt.Printf("处理失败: %v\n", err)
	} else {
		fmt.Printf("处理成功: %s\n", processed)
	}
	
	// 10. 错误聚合
	fmt.Println("\n10. 错误聚合:")
	var multiErr MultiError
	multiErr.Add(validateUser("", "test@example.com"))
	multiErr.Add(validateUser("John", ""))
	multiErr.Add(errors.New("其他错误"))
	
	if multiErr.HasErrors() {
		fmt.Printf("聚合错误: %v\n", multiErr)
	}
}
