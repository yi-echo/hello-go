package main

import (
	"database/sql"
	"fmt"
	"time"
)

// CreateUser 创建用户
func CreateUser(req CreateUserRequest) (*User, error) {
	query := `
		INSERT INTO users (name, email, age, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`

	now := time.Now()
	result, err := db.Exec(query, req.Name, req.Email, req.Age, now, now)
	if err != nil {
		return nil, fmt.Errorf("创建用户失败: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("获取用户ID失败: %v", err)
	}

	user := &User{
		ID:        int(id),
		Name:      req.Name,
		Email:     req.Email,
		Age:       req.Age,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return user, nil
}

// GetUser 根据ID获取用户
func GetUser(id int) (*User, error) {
	query := `SELECT id, name, email, age, created_at, updated_at FROM users WHERE id = ?`
	
	user := &User{}
	err := db.QueryRow(query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Age,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}

	return user, nil
}

// GetAllUsers 获取所有用户
func GetAllUsers() ([]User, error) {
	query := `SELECT id, name, email, age, created_at, updated_at FROM users ORDER BY created_at DESC`
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %v", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(
			&user.ID, &user.Name, &user.Email, &user.Age,
			&user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描用户数据失败: %v", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历用户数据失败: %v", err)
	}

	return users, nil
}

// UpdateUser 更新用户
func UpdateUser(id int, req UpdateUserRequest) (*User, error) {
	// 首先检查用户是否存在
	existingUser, err := GetUser(id)
	if err != nil {
		return nil, err
	}

	// 构建更新查询
	query := "UPDATE users SET updated_at = ?"
	args := []interface{}{time.Now()}

	if req.Name != nil {
		query += ", name = ?"
		args = append(args, *req.Name)
	} else {
		args = append(args, existingUser.Name)
	}

	if req.Email != nil {
		query += ", email = ?"
		args = append(args, *req.Email)
	} else {
		args = append(args, existingUser.Email)
	}

	if req.Age != nil {
		query += ", age = ?"
		args = append(args, *req.Age)
	} else {
		args = append(args, existingUser.Age)
	}

	query += " WHERE id = ?"
	args = append(args, id)

	_, err = db.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("更新用户失败: %v", err)
	}

	// 返回更新后的用户
	return GetUser(id)
}

// DeleteUser 删除用户
func DeleteUser(id int) error {
	// 首先检查用户是否存在
	_, err := GetUser(id)
	if err != nil {
		return err
	}

	query := "DELETE FROM users WHERE id = ?"
	result, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("删除用户失败: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取删除结果失败: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("用户不存在")
	}

	return nil
}
