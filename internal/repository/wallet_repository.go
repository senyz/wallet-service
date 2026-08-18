package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"wallet/internal/models"

	"github.com/google/uuid"
)

type WalletRepository struct {
	db *sql.DB
}

func NewWalletRepository(db *sql.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

func (r *WalletRepository) GetBalance(id uuid.UUID) (int64, error) {
	var balance int64
	query := "SELECT balance FROM wallets WHERE id = $1"
	err := r.db.QueryRow(query, id).Scan(&balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("wallet not found: %w", err)
		}
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}
	return balance, nil
}

func (r *WalletRepository) UpdateBalance(id uuid.UUID, amount int64, operationType models.OperationType) error {
	// Используем оптимистичную блокировку с version и SELECT FOR UPDATE для пессимистичной блокировки
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Получаем текущий баланс с блокировкой строки (SELECT FOR UPDATE)
	var currentBalance int64
	var currentVersion int
	query := "SELECT balance, version FROM wallets WHERE id = $1 FOR UPDATE"
	err = tx.QueryRow(query, id).Scan(&currentBalance, &currentVersion)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("wallet not found: %w", err)
		}
		return fmt.Errorf("failed to get wallet: %w", err)
	}

	var newBalance int64
	switch operationType {
	case models.DEPOSIT:
		newBalance = currentBalance + amount
	case models.WITHDRAW:
		if currentBalance < amount {
			return fmt.Errorf("insufficient funds: balance=%d, amount=%d", currentBalance, amount)
		}
		newBalance = currentBalance - amount
	default:
		return fmt.Errorf("invalid operation type: %s", operationType)
	}

	// Обновляем с проверкой версии (оптимистичная блокировка)
	updateQuery := "UPDATE wallets SET balance = $1, version = version + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND version = $3"
	result, err := tx.Exec(updateQuery, newBalance, id, currentVersion)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		// Версия изменилась, повторяем попытку
		return fmt.Errorf("concurrent update detected, please retry")
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Создает новый кошелек
func (r *WalletRepository) CreateWallet(id uuid.UUID, initialBalance int64) error {
	query := "INSERT INTO wallets (id, balance, version) VALUES ($1, $2, $3)"
	_, err := r.db.Exec(query, id, initialBalance, 1)
	return err
}

// Проверяет существование кошелька
func (r *WalletRepository) WalletExists(id uuid.UUID) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1)"
	err := r.db.QueryRow(query, id).Scan(&exists)
	return exists, err
}

// Удаляет кошелек
func (r *WalletRepository) DeleteWallet(id uuid.UUID) error {
	query := "DELETE FROM wallets WHERE id = $1"
	_, err := r.db.Exec(query, id)
	return err
}
