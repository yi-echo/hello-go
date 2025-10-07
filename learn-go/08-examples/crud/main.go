package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 初始化数据库
	if err := InitDB(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer CloseDB()

	// 设置路由
	router := SetupRoutes()

	// 启动服务器
	port := ":8080"
	log.Printf("服务器启动在端口 %s", port)
	log.Println("API 端点:")
	log.Println("  GET    /health              - 健康检查")
	log.Println("  POST   /api/v1/users        - 创建用户")
	log.Println("  GET    /api/v1/users        - 获取所有用户")
	log.Println("  GET    /api/v1/users/{id}   - 获取单个用户")
	log.Println("  PUT    /api/v1/users/{id}   - 更新用户")
	log.Println("  DELETE /api/v1/users/{id}   - 删除用户")

	// 优雅关闭
	go func() {
		if err := http.ListenAndServe(port, router); err != nil {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务器...")
}
