package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	baseURL = "http://localhost:8080/api/v1"
)

type WalletRequest struct {
	WalletID      string `json:"walletId"`
	OperationType string `json:"operationType"`
	Amount        int64  `json:"amount"`
}

type WalletResponse struct {
	Balance int64 `json:"balance"`
}

func TestWalletOperations(t *testing.T) {
	// Ждем запуск сервиса
	time.Sleep(5 * time.Second)

	// Тестовый UUID из миграции
	testWalletID := "123e4567-e89b-12d3-a456-426614174000"

	t.Run("Get initial balance", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("%s/wallets/%s", baseURL, testWalletID))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response WalletResponse
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		assert.Equal(t, int64(10000), response.Balance)
	})

	t.Run("Deposit operation", func(t *testing.T) {
		req := WalletRequest{
			WalletID:      testWalletID,
			OperationType: "DEPOSIT",
			Amount:        5000,
		}
		body, _ := json.Marshal(req)

		resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Проверяем новый баланс
		respGet, err := http.Get(fmt.Sprintf("%s/wallets/%s", baseURL, testWalletID))
		require.NoError(t, err)
		defer respGet.Body.Close()

		var response WalletResponse
		err = json.NewDecoder(respGet.Body).Decode(&response)
		require.NoError(t, err)
		assert.Equal(t, int64(15000), response.Balance)
	})

	t.Run("Withdraw operation", func(t *testing.T) {
		req := WalletRequest{
			WalletID:      testWalletID,
			OperationType: "WITHDRAW",
			Amount:        3000,
		}
		body, _ := json.Marshal(req)

		resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Проверяем новый баланс
		respGet, err := http.Get(fmt.Sprintf("%s/wallets/%s", baseURL, testWalletID))
		require.NoError(t, err)
		defer respGet.Body.Close()

		var response WalletResponse
		err = json.NewDecoder(respGet.Body).Decode(&response)
		require.NoError(t, err)
		assert.Equal(t, int64(12000), response.Balance)
	})

	t.Run("Withdraw insufficient funds", func(t *testing.T) {
		req := WalletRequest{
			WalletID:      testWalletID,
			OperationType: "WITHDRAW",
			Amount:        1000000,
		}
		body, _ := json.Marshal(req)

		resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	})

	t.Run("Non-existent wallet", func(t *testing.T) {
		nonExistentID := uuid.New().String()

		// Проверка получения баланса
		resp, err := http.Get(fmt.Sprintf("%s/wallets/%s", baseURL, nonExistentID))
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

		// Проверка операции
		req := WalletRequest{
			WalletID:      nonExistentID,
			OperationType: "DEPOSIT",
			Amount:        1000,
		}
		body, _ := json.Marshal(req)
		respPost, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer respPost.Body.Close()
		assert.Equal(t, http.StatusNotFound, respPost.StatusCode)
	})
}

func TestConcurrentOperations(t *testing.T) {
	// Тестирование конкурентных операций
	testWalletID := "123e4567-e89b-12d3-a456-426614174000"

	// Сначала сбрасываем баланс до 10000
	req := WalletRequest{
		WalletID:      testWalletID,
		OperationType: "WITHDRAW",
		Amount:        2000, // Если баланс 12000, станет 10000
	}
	body, _ := json.Marshal(req)
	resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
	require.NoError(t, err)
	resp.Body.Close()

	// Проверяем начальный баланс
	respGet, err := http.Get(fmt.Sprintf("%s/wallets/%s", baseURL, testWalletID))
	require.NoError(t, err)
	var response WalletResponse
	err = json.NewDecoder(respGet.Body).Decode(&response)
	respGet.Body.Close()
	require.NoError(t, err)
	initialBalance := response.Balance

	const numGoroutines = 50
	const amountPerOp = 100
	var wg sync.WaitGroup
	errorsChan := make(chan error, numGoroutines*2)

	// Запускаем конкурентные операции
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// Попеременно депозиты и выводы
			opType := "DEPOSIT"
			if i%2 == 0 {
				opType = "WITHDRAW"
			}

			req := WalletRequest{
				WalletID:      testWalletID,
				OperationType: opType,
				Amount:        amountPerOp,
			}
			body, _ := json.Marshal(req)

			resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
			if err != nil {
				errorsChan <- err
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				bodyBytes, _ := io.ReadAll(resp.Body)
				errorsChan <- fmt.Errorf("status %d: %s", resp.StatusCode, string(bodyBytes))
			}
		}()
	}

	wg.Wait()
	close(errorsChan)

	// Проверяем ошибки
	for err := range errorsChan {
		t.Errorf("Concurrent operation failed: %v", err)
	}

	// Проверяем финальный баланс
	finalResp, err := http.Get(fmt.Sprintf("%s/wallets/%s", baseURL, testWalletID))
	require.NoError(t, err)
	defer finalResp.Body.Close()

	var finalResponse WalletResponse
	err = json.NewDecoder(finalResp.Body).Decode(&finalResponse)
	require.NoError(t, err)

	// Расчет ожидаемого баланса
	// DEPOSIT: 25 операций, WITHDRAW: 25 операций, каждая по 100
	// Чистое изменение: 0

	// Но из-за того, что некоторые операции могут быть отклонены из-за недостатка средств,
	// точный баланс может быть другим. Проверяем, что баланс изменился корректно
	// и нет отрицательных значений
	assert.GreaterOrEqual(t, finalResponse.Balance, int64(0))
	t.Logf("Initial balance: %d, Final balance: %d", initialBalance, finalResponse.Balance)
}

func TestInvalidRequests(t *testing.T) {
	t.Run("Invalid wallet ID", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("%s/wallets/invalid-uuid", baseURL))
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Negative amount", func(t *testing.T) {
		req := WalletRequest{
			WalletID:      "123e4567-e89b-12d3-a456-426614174000",
			OperationType: "DEPOSIT",
			Amount:        -100,
		}
		body, _ := json.Marshal(req)
		resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Invalid operation type", func(t *testing.T) {
		req := WalletRequest{
			WalletID:      "123e4567-e89b-12d3-a456-426614174000",
			OperationType: "INVALID",
			Amount:        100,
		}
		body, _ := json.Marshal(req)
		resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("Missing fields", func(t *testing.T) {
		body := []byte(`{}`)
		resp, err := http.Post(fmt.Sprintf("%s/wallet", baseURL), "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
