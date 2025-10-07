package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// 1. 基本的 goroutine
func sayHello(name string) {
	for i := 0; i < 3; i++ {
		fmt.Printf("Hello %s! (goroutine %d)\n", name, i+1)
		time.Sleep(100 * time.Millisecond)
	}
}

// 2. 带参数的 goroutine
func worker(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("Worker %d 开始处理任务 %d\n", id, job)
		time.Sleep(time.Duration(job) * 100 * time.Millisecond)
		results <- job * 2
		fmt.Printf("Worker %d 完成任务 %d\n", id, job)
	}
}

// 3. 使用 WaitGroup 等待 goroutine 完成
func processWithWaitGroup() {
	var wg sync.WaitGroup
	
	for i := 1; i <= 5; i++ {
		wg.Add(1) // 增加等待计数
		go func(id int) {
			defer wg.Done() // 完成时减少计数
			fmt.Printf("Goroutine %d 开始工作\n", id)
			time.Sleep(time.Duration(id) * 200 * time.Millisecond)
			fmt.Printf("Goroutine %d 完成工作\n", id)
		}(i)
	}
	
	wg.Wait() // 等待所有 goroutine 完成
	fmt.Println("所有 goroutine 都完成了")
}

// 4. 使用 channel 进行通信
func channelExample() {
	// 创建 channel
	ch := make(chan string, 2) // 带缓冲的 channel
	
	// 发送数据到 channel
	go func() {
		ch <- "消息1"
		ch <- "消息2"
		close(ch) // 关闭 channel
	}()
	
	// 从 channel 接收数据
	for msg := range ch {
		fmt.Printf("收到消息: %s\n", msg)
	}
}

// 5. 生产者-消费者模式
func producerConsumer() {
	jobs := make(chan int, 5)
	results := make(chan int, 5)
	
	// 启动 3 个 worker
	for w := 1; w <= 3; w++ {
		go worker(w, jobs, results)
	}
	
	// 发送任务
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)
	
	// 收集结果
	for a := 1; a <= 5; a++ {
		result := <-results
		fmt.Printf("结果: %d\n", result)
	}
}

// 6. Select 语句 - 多路复用
func selectExample() {
	ch1 := make(chan string)
	ch2 := make(chan string)
	
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "来自 ch1 的消息"
	}()
	
	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "来自 ch2 的消息"
	}()
	
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Printf("收到: %s\n", msg1)
		case msg2 := <-ch2:
			fmt.Printf("收到: %s\n", msg2)
		case <-time.After(3 * time.Second):
			fmt.Println("超时了")
		}
	}
}

// 7. 带超时的 channel 操作
func timeoutExample() {
	ch := make(chan string)
	
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "延迟消息"
	}()
	
	select {
	case msg := <-ch:
		fmt.Printf("收到消息: %s\n", msg)
	case <-time.After(1 * time.Second):
		fmt.Println("操作超时")
	}
}

// 8. 互斥锁 (Mutex)
type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func mutexExample() {
	counter := &SafeCounter{}
	var wg sync.WaitGroup
	
	// 启动多个 goroutine 同时修改计数器
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}
	
	wg.Wait()
	fmt.Printf("最终计数: %d\n", counter.Value())
}

// 9. 读写锁 (RWMutex)
type SafeMap struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{
		data: make(map[string]int),
	}
}

func (sm *SafeMap) Set(key string, value int) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.data[key] = value
}

func (sm *SafeMap) Get(key string) (int, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	value, exists := sm.data[key]
	return value, exists
}

func rwMutexExample() {
	safeMap := NewSafeMap()
	var wg sync.WaitGroup
	
	// 写入操作
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i)
			safeMap.Set(key, i*10)
		}(i)
	}
	
	// 读取操作
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", i)
			if value, exists := safeMap.Get(key); exists {
				fmt.Printf("读取 %s: %d\n", key, value)
			}
		}(i)
	}
	
	wg.Wait()
}

// 10. 条件变量 (Cond)
func condExample() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	var ready bool
	
	// 等待者
	go func() {
		mu.Lock()
		for !ready {
			fmt.Println("等待条件满足...")
			cond.Wait()
		}
		fmt.Println("条件已满足，继续执行")
		mu.Unlock()
	}()
	
	// 通知者
	time.Sleep(2 * time.Second)
	mu.Lock()
	ready = true
	fmt.Println("条件已设置，通知等待者")
	cond.Signal()
	mu.Unlock()
	
	time.Sleep(1 * time.Second)
}

func main() {
	fmt.Println("=== Go 并发编程示例 ===\n")
	
	// 1. 基本 goroutine
	fmt.Println("1. 基本 goroutine:")
	go sayHello("Alice")
	go sayHello("Bob")
	time.Sleep(1 * time.Second)
	
	// 2. WaitGroup 示例
	fmt.Println("\n2. WaitGroup 示例:")
	processWithWaitGroup()
	
	// 3. Channel 通信
	fmt.Println("\n3. Channel 通信:")
	channelExample()
	
	// 4. 生产者-消费者
	fmt.Println("\n4. 生产者-消费者模式:")
	producerConsumer()
	
	// 5. Select 语句
	fmt.Println("\n5. Select 语句:")
	selectExample()
	
	// 6. 超时处理
	fmt.Println("\n6. 超时处理:")
	timeoutExample()
	
	// 7. 互斥锁
	fmt.Println("\n7. 互斥锁 (Mutex):")
	mutexExample()
	
	// 8. 读写锁
	fmt.Println("\n8. 读写锁 (RWMutex):")
	rwMutexExample()
	
	// 9. 条件变量
	fmt.Println("\n9. 条件变量 (Cond):")
	condExample()
	
	// 10. 显示 goroutine 数量
	fmt.Printf("\n当前 goroutine 数量: %d\n", runtime.NumGoroutine())
}
