package handler

import (
//	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/PalashSinha14/wallet-service/internal/db"
	"github.com/PalashSinha14/wallet-service/internal/model"
)

var jwtKey = []byte("super-secret-key")

func Register(c *gin.Context) {
	var req model.RegisterRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	_, err := db.DB.Exec(
		"INSERT INTO users(email, password_hash) VALUES (?,?)",
		req.Email, string(hash),
	)

	if err != nil {
		c.JSON(409, gin.H{"error": "user exists"})
		return
	}

	c.JSON(201, gin.H{"message": "registered"})
}

func Login(c *gin.Context) {
	var req model.LoginRequest
	c.ShouldBindJSON(&req)

	var id int
	var hash string
	err := db.DB.QueryRow(
		"SELECT id, password_hash FROM users WHERE email=?",
		req.Email,
	).Scan(&id, &hash)

	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenStr, _ := token.SignedString(jwtKey)

	c.JSON(200, gin.H{"token": tokenStr})
}
