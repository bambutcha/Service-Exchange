# Service-Exchange

Платформа для обмена услугами на блокчейне Ethereum с использованием ERC-20 токенов.

## Быстрый старт

### 1. Запуск Ganache
- Установите и запустите Ganache
- Запишите RPC URL (обычно `http://127.0.0.1:7545`)

### 2. Деплой контракта через Hardhat
```bash
npm install
npx hardhat run scripts/deploy.js --network localhost
```
Скопируйте адрес контракта из вывода.

### 3. Генерация Go биндингов
```bash
cd backend
abigen --abi contracts/ServiceExchange.abi --pkg blockchain --type ServiceExchange --out internal/blockchain/contract.go
```

### 4. Настройка backend
Создайте `backend/.env`:
```env
PORT=8080
RPC_URL=http://127.0.0.1:7545
CONTRACT_ADDRESS=0x...  # Адрес из шага 2
```

### 5. Запуск API
```bash
cd backend
go run cmd/main.go
```

### 6. Использование UI
Откройте `frontend/index.html` в браузере.

## Тестирование через curl

```bash
# Регистрация
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -H "X-Private-Key: <64_HEX_CHARS>" \
  -d '{"username":"user","password":"pass"}'

# Статус
curl -X GET http://localhost:8080/api/status \
  -H "X-Private-Key: <64_HEX_CHARS>"
```

## Структура проекта

```
├── contracts/          # Solidity контракт
├── backend/           # Go API
│   ├── cmd/          # Точка входа
│   ├── internal/     # Внутренние пакеты
│   └── contracts/    # ABI контракта
├── frontend/         # HTML UI
└── scripts/          # Hardhat скрипты
