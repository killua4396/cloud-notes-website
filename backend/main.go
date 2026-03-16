package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./data.db")
	if err != nil {
		return err
	}

	// 创建验证码表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS verification_codes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			phone VARCHAR(11) NOT NULL,
			code VARCHAR(6) NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			expires_at DATETIME NOT NULL
		)
	`)
	if err != nil {
		return err
	}

	// 创建用户表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			phone VARCHAR(11) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	return nil
}

// Health check
func health(c *gin.Context) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "success"})
}

// Send verification code
func sendCode(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Code: 400, Message: "invalid request"})
		return
	}

	// Generate 6-digit code
	code := generateCode(6)
	expiresAt := time.Now().Add(5 * time.Minute)

	// Save to database
	_, err := db.Exec(
		"INSERT INTO verification_codes (phone, code, expires_at) VALUES (?, ?, ?)",
		req.Phone, code, expiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Code: 500, Message: "internal error"})
		return
	}

	// In production, send SMS here
	// For demo, return the code
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    map[string]string{"code": code, "expire_at": expiresAt.Format(time.RFC3339)},
	})
}

// Register
func register(c *gin.Context) {
	var req struct {
		Phone    string `json:"phone" binding:"required"`
		Code     string `json:"code" binding:"required"`
		Password string `json:"password" binding:"required,min=6,max=12"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Code: 400, Message: "invalid request"})
		return
	}

	// Verify code
	var storedCode string
	var expiresAt time.Time
	err := db.QueryRow(
		"SELECT code, expires_at FROM verification_codes WHERE phone = ? ORDER BY created_at DESC LIMIT 1",
		req.Phone,
	).Scan(&storedCode, &expiresAt)
	if err != nil {
		c.JSON(http.StatusUnauthorized, Response{Code: 401, Message: "invalid code"})
		return
	}

	if time.Now().After(expiresAt) {
		c.JSON(http.StatusUnauthorized, Response{Code: 401, Message: "code expired"})
		return
	}

	if storedCode != req.Code {
		c.JSON(http.StatusUnauthorized, Response{Code: 401, Message: "incorrect code"})
		return
	}

	// Check password length
	if len(req.Password) < 6 || len(req.Password) > 12 {
		c.JSON(http.StatusBadRequest, Response{Code: 400, Message: "password must be 6-12 characters"})
		return
	}

	// Hash password (simple hex encoding for demo)
	passwordHash := hex.EncodeToString([]byte(req.Password))

	// Save user
	result, err := db.Exec(
		"INSERT INTO users (phone, password_hash) VALUES (?, ?)",
		req.Phone, passwordHash,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Code: 500, Message: "phone already registered"})
		return
	}

	userId, _ := result.LastInsertId()
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    map[string]int64{"user_id": userId},
	})
}

func generateCode(length int) string {
	result := ""
	for i := 0; i < length; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(10))
		result += n.String()
	}
	return result
}

func main() {
	if err := initDB(); err != nil {
		panic(err)
	}
	defer db.Close()

	r := gin.Default()

	r.GET("/api/health", health)
	r.POST("/api/send-code", sendCode)
	r.POST("/api/register", register)

	r.Run(":8080")
}
