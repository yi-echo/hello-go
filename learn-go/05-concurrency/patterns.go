package main

import (
	"fmt"
	"sync"
	"time"
)

// 1. 扇出模式 (Fan-out) - 一个输入，多个输出
func fanOut(input <-chan int, outputs []chan<- int) {
	defer func() {
		for _, output := range outputs {
			close(output)
		}
	}()
	
	for data := range input {
		for _, output := range outputs {
			select {
			case output <- data:
			default:
				// 如果输出 channel 满了，跳过
			}
		}
	}
}

// 2. 扇入模式 (Fan-in) - 多个输入，一个输出
func fanIn(inputs ...<-chan int) <-chan int {
	output := make(chan int)
	var wg sync.WaitGroup
	
	for _, input := range inputs {
		wg.Add(1)
		go func(ch <-chan int) {
			defer wg.Done()
			for data := range ch {
				output <- data
			}
		}(input)
	}
	
	go func() {
		wg.Wait()
		close(output)
	}()
	
	return output
}

// 3. 管道模式 (Pipeline)
func stage1(input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for data := range input {
			output <- data * 2 // 乘以2
		}
	}()
	return output
}

func stage2(input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for data := range input {
			output <- data + 1 // 加1
		}
	}()
	return output
}

func stage3(input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for data := range input {
			output <- data * data // 平方
		}
	}()
	return output
}

// 4. 工作池模式 (Worker Pool)
type Job struct {
	ID   int
	Data string
}

type Result struct {
	JobID int
	Data  string
	Error error
}

func workerPool(jobs <-chan Job, results chan<- Result, workerID int) {
	for job := range jobs {
		// 模拟工作
		time.Sleep(100 * time.Millisecond)
		
		// 处理工作
		result := fmt.Sprintf("Worker %d 处理了: %s", workerID, job.Data)
		
		results <- Result{
			JobID: job.ID,
			Data:  result,
			Error: nil,
		}
	}
}

// 5. 限流模式 (Rate Limiting)
type RateLimiter struct {
	rate   time.Duration
	bucket chan struct{}
}

func NewRateLimiter(rate time.Duration, burst int) *RateLimiter {
	rl := &RateLimiter{
		rate:   rate,
		bucket: make(chan struct{}, burst),
	}
	
	// 填充 bucket
	for i := 0; i < burst; i++ {
		rl.bucket <- struct{}{}
	}
	
	// 启动补充 goroutine
	go rl.refill()
	
	return rl
}

func (rl *RateLimiter) refill() {
	ticker := time.NewTicker(rl.rate)
	defer ticker.Stop()
	
	for range ticker.C {
		select {
		case rl.bucket <- struct{}{}:
		default:
			// bucket 已满
		}
	}
}

func (rl *RateLimiter) Allow() bool {
	select {
	case <-rl.bucket:
		return true
	default:
		return false
	}
}

// 6. 断路器模式 (Circuit Breaker)
type CircuitBreaker struct {
	failureCount int
	threshold    int
	timeout      time.Duration
	lastFailure  time.Time
	state        string // "closed", "open", "half-open"
}

func NewCircuitBreaker(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		threshold: threshold,
		timeout:   timeout,
		state:     "closed",
	}
}

func (cb *CircuitBreaker) Call(fn func() error) error {
	if cb.state == "open" {
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = "half-open"
		} else {
			return fmt.Errorf("断路器开启，拒绝调用")
		}
	}
	
	err := fn()
	if err != nil {
		cb.failureCount++
		cb.lastFailure = time.Now()
		
		if cb.failureCount >= cb.threshold {
			cb.state = "open"
		}
		return err
	}
	
	// 成功调用，重置计数器
	cb.failureCount = 0
	cb.state = "closed"
	return nil
}

// 7. 发布-订阅模式 (Pub-Sub)
type Publisher struct {
	subscribers map[string][]chan string
	mu          sync.RWMutex
}

func NewPublisher() *Publisher {
	return &Publisher{
		subscribers: make(map[string][]chan string),
	}
}

func (p *Publisher) Subscribe(topic string) <-chan string {
	p.mu.Lock()
	defer p.mu.Unlock()
	
	ch := make(chan string, 1)
	p.subscribers[topic] = append(p.subscribers[topic], ch)
	return ch
}

func (p *Publisher) Publish(topic, message string) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	
	for _, ch := range p.subscribers[topic] {
		select {
		case ch <- message:
		default:
			// 如果 channel 满了，跳过
		}
	}
}

// 8. 超时模式 (Timeout)
func withTimeout(fn func() error, timeout time.Duration) error {
	done := make(chan error, 1)
	
	go func() {
		done <- fn()
	}()
	
	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		return fmt.Errorf("操作超时")
	}
}

// 9. 重试模式 (Retry)
func retry(fn func() error, maxRetries int, delay time.Duration) error {
	var err error
	
	for i := 0; i <= maxRetries; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		
		if i < maxRetries {
			time.Sleep(delay)
		}
	}
	
	return fmt.Errorf("重试 %d 次后仍然失败: %v", maxRetries, err)
}

// 10. 批量处理模式 (Batch Processing)
func batchProcessor(items []int, batchSize int, processor func([]int) error) error {
	for i := 0; i < len(items); i += batchSize {
		end := i + batchSize
		if end > len(items) {
			end = len(items)
		}
		
		batch := items[i:end]
		if err := processor(batch); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	fmt.Println("=== Go 并发模式示例 ===\n")
	
	// 1. 扇出模式
	fmt.Println("1. 扇出模式:")
	input := make(chan int)
	outputs := []chan<- int{make(chan int, 1), make(chan int, 1), make(chan int, 1)}
	
	go fanOut(input, outputs)
	
	// 发送数据
	go func() {
		for i := 1; i <= 3; i++ {
			input <- i
		}
		close(input)
	}()
	
	// 接收数据
	for i, output := range outputs {
		go func(ch <-chan int, id int) {
			for data := range ch {
				fmt.Printf("输出 %d 收到: %d\n", id, data)
			}
		}(output, i)
	}
	time.Sleep(1 * time.Second)
	
	// 2. 管道模式
	fmt.Println("\n2. 管道模式:")
	pipelineInput := make(chan int)
	
	// 构建管道
	stage1Output := stage1(pipelineInput)
	stage2Output := stage2(stage1Output)
	stage3Output := stage3(stage2Output)
	
	// 发送数据
	go func() {
		for i := 1; i <= 5; i++ {
			pipelineInput <- i
		}
		close(pipelineInput)
	}()
	
	// 接收最终结果
	for result := range stage3Output {
		fmt.Printf("管道结果: %d\n", result)
	}
	
	// 3. 工作池模式
	fmt.Println("\n3. 工作池模式:")
	jobs := make(chan Job, 10)
	results := make(chan Result, 10)
	
	// 启动 3 个 worker
	for w := 1; w <= 3; w++ {
		go workerPool(jobs, results, w)
	}
	
	// 发送任务
	go func() {
		for j := 1; j <= 5; j++ {
			jobs <- Job{ID: j, Data: fmt.Sprintf("任务 %d", j)}
		}
		close(jobs)
	}()
	
	// 收集结果
	for r := 1; r <= 5; r++ {
		result := <-results
		fmt.Printf("结果: %s\n", result.Data)
	}
	
	// 4. 限流模式
	fmt.Println("\n4. 限流模式:")
	limiter := NewRateLimiter(200*time.Millisecond, 3)
	
	for i := 0; i < 10; i++ {
		if limiter.Allow() {
			fmt.Printf("请求 %d: 允许\n", i+1)
		} else {
			fmt.Printf("请求 %d: 被限流\n", i+1)
		}
		time.Sleep(100 * time.Millisecond)
	}
	
	// 5. 断路器模式
	fmt.Println("\n5. 断路器模式:")
	cb := NewCircuitBreaker(3, 2*time.Second)
	
	for i := 0; i < 5; i++ {
		err := cb.Call(func() error {
			if i < 3 {
				return fmt.Errorf("模拟错误")
			}
			return nil
		})
		
		if err != nil {
			fmt.Printf("调用 %d: %v\n", i+1, err)
		} else {
			fmt.Printf("调用 %d: 成功\n", i+1)
		}
	}
	
	// 6. 发布-订阅模式
	fmt.Println("\n6. 发布-订阅模式:")
	pub := NewPublisher()
	
	// 订阅者
	sub1 := pub.Subscribe("news")
	sub2 := pub.Subscribe("news")
	
	// 启动订阅者
	go func() {
		for msg := range sub1 {
			fmt.Printf("订阅者1收到: %s\n", msg)
		}
	}()
	
	go func() {
		for msg := range sub2 {
			fmt.Printf("订阅者2收到: %s\n", msg)
		}
	}()
	
	// 发布消息
	pub.Publish("news", "重要新闻1")
	pub.Publish("news", "重要新闻2")
	time.Sleep(1 * time.Second)
	
	// 7. 超时模式
	fmt.Println("\n7. 超时模式:")
	err := withTimeout(func() error {
		time.Sleep(2 * time.Second)
		return nil
	}, 1*time.Second)
	
	if err != nil {
		fmt.Printf("超时错误: %v\n", err)
	}
	
	// 8. 重试模式
	fmt.Println("\n8. 重试模式:")
	retryCount := 0
	err = retry(func() error {
		retryCount++
		if retryCount < 3 {
			return fmt.Errorf("模拟失败")
		}
		return nil
	}, 3, 100*time.Millisecond)
	
	if err != nil {
		fmt.Printf("重试失败: %v\n", err)
	} else {
		fmt.Printf("重试成功，尝试了 %d 次\n", retryCount)
	}
	
	// 9. 批量处理模式
	fmt.Println("\n9. 批量处理模式:")
	items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	err = batchProcessor(items, 3, func(batch []int) error {
		fmt.Printf("处理批次: %v\n", batch)
		return nil
	})
	
	if err != nil {
		fmt.Printf("批量处理错误: %v\n", err)
	}
}
