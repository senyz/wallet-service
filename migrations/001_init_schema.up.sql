CREATE TABLE IF NOT EXISTS wallets (
    id UUID PRIMARY KEY,
    balance BIGINT NOT NULL DEFAULT 0,
    version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_wallets_id ON wallets(id);

-- Добавляем тестовый кошелек для демонстрации
INSERT INTO wallets (id, balance, version) 
VALUES ('123e4567-e89b-12d3-a456-426614174000', 10000, 1)
ON CONFLICT (id) DO NOTHING;