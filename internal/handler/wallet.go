package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/PalashSinha14/wallet-service/internal/db"
	"github.com/PalashSinha14/wallet-service/internal/model"
)
func GetBalance(c *gin.Context) {
	userID := c.GetInt("user_id")
	assetID := c.Param("asset_id")

	var balance int
	db.DB.QueryRow(`
		SELECT COALESCE(SUM(le.amount),0)
		FROM ledger_entries le
		JOIN wallets w ON w.id=le.wallet_id
		WHERE w.user_id=? AND w.asset_id=?`,
		userID, assetID,
	).Scan(&balance)

	c.JSON(200, gin.H{"balance": balance})
}
func CreditWallet(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req model.WalletRequest
	c.ShouldBindJSON(&req)

	tx, _ := db.DB.Begin()
	defer tx.Rollback()

	var walletID int
	tx.QueryRow(
		"SELECT id FROM wallets WHERE user_id=? AND asset_id=?",
		userID, req.AssetID,
	).Scan(&walletID)

	tx.Exec(`
		INSERT INTO ledger_entries(wallet_id, amount, reference_id, type)
		VALUES (?,?,?,?)`,
		walletID, req.Amount, req.ReferenceID, req.Type,
	)

	tx.Commit()
	c.JSON(201, gin.H{"status": "credited"})
}
func DebitWallet(c *gin.Context) {
	userID := c.GetInt("user_id")
	var req model.WalletRequest
	c.ShouldBindJSON(&req)

	tx, _ := db.DB.Begin()
	defer tx.Rollback()

	var walletID int
	tx.QueryRow(
		"SELECT id FROM wallets WHERE user_id=? AND asset_id=?",
		userID, req.AssetID,
	).Scan(&walletID)

	var balance int
	tx.QueryRow(
		"SELECT COALESCE(SUM(amount),0) FROM ledger_entries WHERE wallet_id=?",
		walletID,
	).Scan(&balance)

	if balance < req.Amount {
		c.JSON(400, gin.H{"error": "insufficient balance"})
		return
	}

	tx.Exec(`
		INSERT INTO ledger_entries(wallet_id, amount, reference_id, type)
		VALUES (?,?,?,'SPEND')`,
		walletID, -req.Amount, req.ReferenceID,
	)

	tx.Commit()
	c.JSON(201, gin.H{"status": "debited"})
}
