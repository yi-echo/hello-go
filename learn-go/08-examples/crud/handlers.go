package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// CreateUserHandler 创建用户处理器
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "无效的请求数据")
		return
	}

	// 验证必填字段
	if req.Name == "" || req.Email == "" {
		respondWithError(w, http.StatusBadRequest, "姓名和邮箱是必填字段")
		return
	}

	user, err := CreateUser(req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, Response{
		Success: true,
		Message: "用户创建成功",
		Data:    user,
	})
}

// GetUserHandler 获取单个用户处理器
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "无效的用户ID")
		return
	}

	user, err := GetUser(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "获取用户成功",
		Data:    user,
	})
}

// GetAllUsersHandler 获取所有用户处理器
func GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	users, err := GetAllUsers()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "获取用户列表成功",
		Data:    users,
	})
}

// UpdateUserHandler 更新用户处理器
func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "无效的用户ID")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "无效的请求数据")
		return
	}

	user, err := UpdateUser(id, req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "用户更新成功",
		Data:    user,
	})
}

// DeleteUserHandler 删除用户处理器
func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "无效的用户ID")
		return
	}

	err = DeleteUser(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "用户删除成功",
	})
}

// respondWithJSON 返回JSON响应
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// respondWithError 返回错误响应
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, Response{
		Success: false,
		Message: message,
	})
}

// SetupRoutes 设置路由
func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	// API路由
	api := r.PathPrefix("/api/v1").Subrouter()
	
	// 用户相关路由
	api.HandleFunc("/users", CreateUserHandler).Methods("POST")
	api.HandleFunc("/users", GetAllUsersHandler).Methods("GET")
	api.HandleFunc("/users/{id}", GetUserHandler).Methods("GET")
	api.HandleFunc("/users/{id}", UpdateUserHandler).Methods("PUT")
	api.HandleFunc("/users/{id}", DeleteUserHandler).Methods("DELETE")

	// 健康检查路由
	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		respondWithJSON(w, http.StatusOK, Response{
			Success: true,
			Message: "服务运行正常",
		})
	}).Methods("GET")

	return r
}
