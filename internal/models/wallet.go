package models

import (
	"time"

	"github.com/google/uuid"
)

type Wallet struct {
	ID        uuid.UUID `json:"id"`
	Balance   int64     `json:"balance"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type OperationType string

const (
	DEPOSIT  OperationType = "DEPOSIT"
	WITHDRAW OperationType = "WITHDRAW"
)

type WalletRequest struct {
	WalletID      uuid.UUID     `json:"walletId" binding:"required"`
	OperationType OperationType `json:"operationType" binding:"required,oneof=DEPOSIT WITHDRAW"`
	Amount        int64         `json:"amount" binding:"required,gt=0"`
}

type WalletResponse struct {
	Balance int64 `json:"balance"`
}
