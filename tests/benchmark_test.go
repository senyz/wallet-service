package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"testing"
	"time"

	"wallet/internal/config"
	"wallet/internal/database"
	"wallet/internal/repository"

	"github.com/google/uuid"
)

// setupTestWallet создает тестовый кошелек с блокировкой для параллельных тестов
var (
	setupMutex sync.Mutex
)

// Используем HTTP клиент с переиспользованием соединений

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	},
}

func setupTestWallet(b *testing.B, initialBalance int64) (uuid.UUID, func()) {
	setupMutex.Lock()
	defer setupMutex.Unlock()

	cfg := config.LoadConfig()
	db, err := database.NewDatabase(cfg)
	if err != nil {
		b.Fatalf("Failed to connect to database: %v", err)
	}

	walletID := uuid.New()
	repo := repository.NewWalletRepository(db.Conn)

	// Создаем кошелек
	err = repo.CreateWallet(walletID, initialBalance)
	if err != nil {
		db.Close()
		b.Fatalf("Failed to create wallet: %v", err)
	}

	cleanup := func() {
		delDB, err := database.NewDatabase(cfg)
		if err != nil {
			log.Printf("Failed to connect for deletion: %v", err)
			return
		}
		defer delDB.Close()

		delRepo := repository.NewWalletRepository(delDB.Conn)
		if err := delRepo.DeleteWallet(walletID); err != nil {
			log.Printf("Failed to delete wallet %s: %v", walletID, err)
		}
		db.Close()
	}

	return walletID, cleanup
}

// Бенчмарк с правильным созданием кошелька
func BenchmarkWalletOperation(b *testing.B) {
	walletID, cleanup := setupTestWallet(b, 10000)
	defer cleanup()

	b.Logf("Created wallet with ID: %s", walletID.String())
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := WalletRequest{
			WalletID:      walletID.String(),
			OperationType: "DEPOSIT",
			Amount:        10,
		}
		body, _ := json.Marshal(req)

		resp, err := httpClient.Post(baseURL+"/wallet", "application/json", bytes.NewBuffer(body))
		if err != nil {
			b.Fatalf("Request failed: %v", err)
		}

		if resp.StatusCode != http.StatusOK {
			buf := new(bytes.Buffer)
			buf.ReadFrom(resp.Body)
			resp.Body.Close()
			b.Fatalf("Expected status 200, got %d, body: %s", resp.StatusCode, buf.String())
		}
		resp.Body.Close()
	}
}

// Бенчмарк с разными типами операций
func BenchmarkWalletMixedOperations(b *testing.B) {
	walletID, cleanup := setupTestWallet(b, 100000)
	defer cleanup()

	b.Logf("Created wallet with ID: %s", walletID.String())
	b.ResetTimer()

	operations := []string{"DEPOSIT", "WITHDRAW"}

	for i := 0; i < b.N; i++ {
		opType := operations[i%len(operations)]
		amount := int64(10)

		if opType == "WITHDRAW" {
			amount = 5
		}

		req := WalletRequest{
			WalletID:      walletID.String(),
			OperationType: opType,
			Amount:        amount,
		}
		body, _ := json.Marshal(req)

		resp, err := httpClient.Post(baseURL+"/wallet", "application/json", bytes.NewBuffer(body))
		if err != nil {
			b.Fatalf("Request failed: %v", err)
		}

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusBadRequest {
			buf := new(bytes.Buffer)
			buf.ReadFrom(resp.Body)
			resp.Body.Close()
			b.Fatalf("Unexpected status %d, body: %s", resp.StatusCode, buf.String())
		}
		resp.Body.Close()
	}
}

// Бенчмарк с параллельными запросами (улучшенный)
func BenchmarkWalletOperationParallel(b *testing.B) {
	walletID, cleanup := setupTestWallet(b, 1000000)
	defer cleanup()

	b.Logf("Created wallet with ID: %s", walletID.String())
	b.ResetTimer()

	// Создаем клиент для каждого потока
	b.RunParallel(func(pb *testing.PB) {
		var client = httpClient
		for pb.Next() {
			req := WalletRequest{
				WalletID:      walletID.String(),
				OperationType: "DEPOSIT",
				Amount:        1,
			}
			body, _ := json.Marshal(req)

			resp, err := client.Post(baseURL+"/wallet", "application/json", bytes.NewBuffer(body))
			if err != nil {
				b.Fatalf("Request failed: %v", err)
			}

			if resp.StatusCode != http.StatusOK {
				buf := new(bytes.Buffer)
				buf.ReadFrom(resp.Body)
				resp.Body.Close()
				b.Fatalf("Expected status 200, got %d, body: %s", resp.StatusCode, buf.String())
			}
			resp.Body.Close()
		}
	})
}

// Тест производительности с разной нагрузкой
func BenchmarkWalletOperationLoad(b *testing.B) {
	// Тестируем с разными размерами транзакций
	sizes := []int64{1, 10, 100, 1000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("Amount_%d", size), func(b *testing.B) {
			walletID, cleanup := setupTestWallet(b, 1000000)
			defer cleanup()

			client := httpClient

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				req := WalletRequest{
					WalletID:      walletID.String(),
					OperationType: "DEPOSIT",
					Amount:        size,
				}
				body, _ := json.Marshal(req)

				resp, err := client.Post(baseURL+"/wallet", "application/json", bytes.NewBuffer(body))
				if err != nil {
					b.Fatalf("Request failed: %v", err)
				}
				resp.Body.Close()

				if resp.StatusCode != http.StatusOK {
					b.Fatalf("Expected status 200, got %d", resp.StatusCode)
				}
			}
		})
	}
}
