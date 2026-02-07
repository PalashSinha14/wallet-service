package main

import (
	"github.com/gin-gonic/gin"

	"github.com/PalashSinha14/wallet-service/internal/db"
	"github.com/PalashSinha14/wallet-service/internal/handler"
	"github.com/PalashSinha14/wallet-service/internal/middleware"
)

func main() {
	db.Connect()

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.String(200, "OK")
	})

	r.POST("/auth/register", handler.Register)
	r.POST("/auth/login", handler.Login)

	auth := r.Group("/")
	auth.Use(middleware.JWTAuth())
	{
		auth.GET("/me", handler.GetMe)
		auth.GET("/wallets/:asset_id/balance", handler.GetBalance)
		auth.POST("/wallets/credit", handler.CreditWallet)
		auth.POST("/wallets/debit", handler.DebitWallet)
		//auth.GET("/wallets/:asset_id/transactions", handler.GetTransactions)
	}

	r.POST("/admin/wallets/credit", handler.AdminCredit)

	r.Run(":8080")
}
