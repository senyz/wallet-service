package service

import (
	"fmt"
	"sync"
	"time"

	"wallet/internal/models"
	"wallet/internal/repository"

	"github.com/google/uuid"
)

type WalletService struct {
	repo    *repository.WalletRepository
	mu      sync.RWMutex
	retry   int
	backoff time.Duration
}

func NewWalletService(repo *repository.WalletRepository) *WalletService {
	return &WalletService{
		repo:    repo,
		retry:   3,
		backoff: 10 * time.Millisecond,
	}
}

func (s *WalletService) ProcessOperation(req models.WalletRequest) error {
	// Валидация
	if req.Amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}

	if req.OperationType != models.DEPOSIT && req.OperationType != models.WITHDRAW {
		return fmt.Errorf("invalid operation type")
	}

	// Проверяем существование кошелька
	exists, err := s.repo.WalletExists(req.WalletID)
	if err != nil {
		return fmt.Errorf("failed to check wallet existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("wallet not found")
	}

	// Выполняем операцию с повторными попытками при конкурентных обновлениях
	var lastErr error
	for attempt := 0; attempt < s.retry; attempt++ {
		err = s.repo.UpdateBalance(req.WalletID, req.Amount, req.OperationType)
		if err == nil {
			return nil
		}

		lastErr = err

		// Если ошибка не связана с конкурентностью, не повторяем
		if err.Error() != "concurrent update detected, please retry" {
			return err
		}

		// Экспоненциальная задержка между попытками
		time.Sleep(s.backoff * time.Duration(1<<attempt))
	}

	return fmt.Errorf("failed after %d retries: %w", s.retry, lastErr)
}

func (s *WalletService) GetBalance(id uuid.UUID) (int64, error) {
	return s.repo.GetBalance(id)
}
