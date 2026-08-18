# ИНСТРУКЦИЯ ПО ЗАПУСКУ WALLET SERVICE

## Клонирование репозитория
```bash
git clone <repository-url>
cd wallet-service
```
## Запуск через Docker Compose
```bash
cp config.env.tmp config.env
docker-compose up -d
```
## Проверка статуса
``` bash
docker-compose ps
curl http://localhost:8080/health
```
## Просмотр логов
``` bash
docker-compose logs -f wallet-service
```
## Остановка
``` bash
docker-compose down
```
## Полная очистка (с удалением данных)
``` bash
docker-compose down -v
```
# API ЭНДПОИНТЫ

Операция с кошельком
```bash
POST /api/v1/wallet
```
Тело запроса (JSON):
```
{
"walletId": "123e4567-e89b-12d3-a456-426614174000",
"operationType": "DEPOSIT",
"amount": 1000
}
```
Успешный ответ:
```
{
"message": "Operation completed successfully"
}
```

## Получение баланса
```
GET /api/v1/wallets/{WALLET_UUID}
```
Успешный ответ:
```
{
"balance": 11000
}
```

## ПРИМЕРЫ ЗАПРОСОВ (через curl)

Получение баланса тестового кошелька (ID: 123e4567-e89b-12d3-a456-426614174000)
```
curl http://localhost:8080/api/v1/wallets/123e4567-e89b-12d3-a456-426614174000
```
Депозит 1000
```
curl -X POST http://localhost:8080/api/v1/wallet -H "Content-Type: application/json" -d '{"walletId":"123e4567-e89b-12d3-a456-426614174000","operationType":"DEPOSIT","amount":1000}'
```
Вывод 500
```
curl -X POST http://localhost:8080/api/v1/wallet -H "Content-Type: application/json" -d '{"walletId":"123e4567-e89b-12d3-a456-426614174000","operationType":"WITHDRAW","amount":500}'
```
## ТЕСТИРОВАНИЕ

Запуск всех интеграционных тестов
```
go test -v ./tests/...
```
Тест конкурентных операций (50 параллельных запросов)
```
go test -v ./tests/ -run TestConcurrentOperations
```
Нагрузочный тест (100 запросов) 
```
wrk -t4 -c100 -d30s --script=bench.lua --latency http://localhost:8080/api/v1/wallet
```
## ПЕРЕМЕННЫЕ ОКРУЖЕНИЯ (файл config.env)
``` 
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=walletdb
DB_SSLMODE=disable
SERVER_PORT=8080
```
## СТРУКТУРА БАЗЫ ДАННЫХ
```
Таблица wallets:

id UUID (PRIMARY KEY)
balance BIGINT NOT NULL DEFAULT 0
version INT NOT NULL DEFAULT 1
created_at TIMESTAMP WITH TIME ZONE
updated_at TIMESTAMP WITH TIME ZONE
```
### Тестовый кошелек уже создан:
ID: 123e4567-e89b-12d3-a456-426614174000
Начальный баланс: 10000

## ОБРАБОТКА КОНКУРЕНТНЫХ ЗАПРОСОВ

Используется SELECT FOR UPDATE для блокировки строки.

Поле version обеспечивает оптимистичную блокировку.

При конфликте выполняется до 3 повторных попыток с экспоненциальной задержкой.

Пул соединений с БД до 50.

## ВОЗМОЖНЫЕ ОШИБКИ

400 – Неверный запрос или недостаточно средств.
404 – Кошелек не найден.
500 – Внутренняя ошибка сервера.

## УСТРАНЕНИЕ НЕПОЛАДОК

Если контейнер не запускается:
```
docker-compose logs
docker-compose restart
```
Если база недоступна:
```
docker-compose ps postgres
docker-compose restart postgres
```
Проверка переменных окружения внутри контейнера:
```
docker-compose exec wallet-service env | grep DB_
```
