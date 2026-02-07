package model

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type WalletRequest struct {
	AssetID     int    `json:"asset_id"`
	Amount      int    `json:"amount"`
	ReferenceID string `json:"reference_id"`
	Type        string `json:"type"`
}
