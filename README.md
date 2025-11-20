# gRPC Banking Service - Учебный проект

Этот проект демонстрирует возможности **Protocol Buffers (protobuf)** и **gRPC** на примере банковского сервиса. Проект создан для изучения всех основных типов данных protobuf и всех типов RPC методов в gRPC.

## Содержание

- [Возможности protobuf](#возможности-protobuf)
- [Типы RPC методов](#типы-rpc-методов)
- [Установка и запуск](#установка-и-запуск)
- [Примеры использования](#примеры-использования)
- [Тестирование](#тестирование)

## Возможности protobuf

### 1. Enum типы

В проекте используются enum для типизации данных:

- **AccountType**: `CHECKING`, `SAVINGS`, `CREDIT`
- **TransactionType**: `DEPOSIT`, `WITHDRAWAL`, `TRANSFER`
- **Currency**: `USD`, `EUR`, `RUB`
- **TransactionStatus**: `PENDING`, `COMPLETED`, `FAILED`

Пример использования в proto:
```protobuf
enum AccountType {
  ACCOUNT_TYPE_UNSPECIFIED = 0;
  CHECKING = 1;
  SAVINGS = 2;
  CREDIT = 3;
}
```

### 2. Nested Messages (Вложенные сообщения)

Демонстрируется использование вложенных сообщений для структурирования данных:

- `Address` внутри `Customer`
- `TransactionDetails` внутри `Transaction`

Пример:
```protobuf
message Customer {
  string customer_id = 1;
  Address address = 6; // Вложенное сообщение
}

message Address {
  string street = 1;
  string city = 2;
  // ...
}
```

### 3. Repeated поля

Используется для списков данных:

- `repeated Account accounts` в `ListAccountsResponse`
- `repeated Transaction transactions` в `ListTransactionsResponse`

Пример:
```protobuf
message ListAccountsResponse {
  repeated Account accounts = 1; // Список счетов
  int32 total_count = 2;
}
```

### 4. Map типы

Используется для ключ-значение структур:

- `map<string, double> balances_by_currency` - балансы по валютам
- `map<string, string> metadata` - метаданные транзакций

Пример:
```protobuf
message GetBalanceResponse {
  map<string, double> balances_by_currency = 4;
}
```

### 5. Oneof поля

Демонстрирует условные поля, где только одно может быть установлено:

- `PaymentMethod` с вариантами: `card_payment`, `bank_transfer`, `cash_payment`

Пример:
```protobuf
message PaymentMethod {
  oneof payment_type {
    CardPayment card_payment = 1;
    BankTransfer bank_transfer = 2;
    CashPayment cash_payment = 3;
  }
}
```

### 6. Well-known Types

Использование стандартных типов protobuf:

- `google.protobuf.Timestamp` - для дат и времени
- `google.protobuf.Duration` - для длительности операций
- `google.protobuf.Empty` - для методов без параметров

Пример:
```protobuf
message Transaction {
  google.protobuf.Timestamp created_at = 7;
  google.protobuf.Duration processing_duration = 9;
}
```

### 7. Reserved поля

Демонстрирует использование reserved для обратной совместимости:

```protobuf
message Address {
  // ...
  reserved 6 to 10;
  reserved "old_field_1", "old_field_2";
}
```

## Типы RPC методов

### 1. Unary RPC (Один запрос - один ответ)

Стандартный тип RPC метода:

- `GetAccount` - получить информацию о счете
- `GetBalance` - получить баланс счета
- `CreateAccount` - создать новый счет
- `GetTransaction` - получить информацию о транзакции
- `GetAccountStatus` - статус сервера
- `ProcessPayment` - обработать платеж
- `Transfer` - выполнить перевод
- `ListAccounts` - получить список счетов
- `ListTransactions` - получить историю транзакций

Пример:
```protobuf
rpc GetAccount (GetAccountRequest) returns (GetAccountResponse);
```

### 2. Server-side Streaming RPC

Сервер отправляет поток данных клиенту:

- `StreamTransactions` - поток транзакций по счету
- `StreamAccountUpdates` - поток обновлений баланса в реальном времени

Пример:
```protobuf
rpc StreamTransactions (ListTransactionsRequest) returns (stream Transaction);
```

**Использование**: Мониторинг транзакций в реальном времени, отправка больших объемов данных.

### 3. Client-side Streaming RPC

Клиент отправляет поток данных серверу:

- `BatchTransfer` - массовый перевод средств
- `BatchCreateAccounts` - массовое создание счетов

Пример:
```protobuf
rpc BatchTransfer (stream TransferRequest) returns (TransferResponse);
```

**Использование**: Массовые операции, загрузка больших объемов данных.

### 4. Bidirectional Streaming RPC

Двусторонний поток данных:

- `RealTimeMonitoring` - мониторинг транзакций в реальном времени
- `FraudDetection` - обнаружение мошенничества

Пример:
```protobuf
rpc RealTimeMonitoring (stream GetTransactionRequest) returns (stream Transaction);
```

**Использование**: Интерактивные операции, чаты, real-time системы.

## Установка и запуск

### Требования

- Go 1.25+
- protoc (Protocol Buffer Compiler)
- protoc-gen-go и protoc-gen-go-grpc плагины

### Установка зависимостей

```bash
# Установка protoc (macOS)
brew install protobuf

# Установка Go плагинов
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### Генерация кода из proto

```bash
export PATH=$PATH:$(go env GOPATH)/bin
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       bank.proto
```

### Запуск сервера

```bash
# Запуск с дефолтными настройками
go run cmd/server/main.go

# Запуск с кастомным портом
GRPC_PORT=:50052 go run cmd/server/main.go
```

## Примеры использования

### Unary RPC - GetAccount

**Запрос:**
```json
{
  "account_id": "ACC-1234567890"
}
```

**Ответ:**
```json
{
  "account": {
    "account_id": "ACC-1234567890",
    "customer_id": "CUST-001",
    "account_type": "CHECKING",
    "currency": "USD",
    "balance": 1000.50,
    "created_at": "2024-01-15T10:30:00Z",
    "is_active": true
  }
}
```

### Unary RPC - CreateAccount

**Запрос:**
```json
{
  "customer_id": "CUST-001",
  "account_type": "SAVINGS",
  "currency": "USD",
  "initial_balance": 500.0
}
```

### Server-side Streaming - StreamTransactions

Сервер отправляет транзакции потоком по мере их обработки.

### Client-side Streaming - BatchTransfer

Клиент отправляет множество запросов на перевод, сервер обрабатывает их пакетно.

### Bidirectional Streaming - FraudDetection

Клиент отправляет транзакции для проверки, сервер отправляет результаты анализа в реальном времени.

## Тестирование

### Использование grpcurl

```bash
# Установка grpcurl
brew install grpcurl

# Получить список методов
grpcurl -plaintext localhost:50051 list

# Вызвать метод GetAccountStatus
grpcurl -plaintext localhost:50051 bank.BankService/GetAccountStatus

# Создать счет
grpcurl -plaintext -d '{
  "customer_id": "CUST-001",
  "account_type": "CHECKING",
  "currency": "USD",
  "initial_balance": 1000.0
}' localhost:50051 bank.BankService/CreateAccount
```

### Использование Postman

1. Откройте Postman
2. Создайте новый gRPC запрос
3. Укажите Server URL: `localhost:50051`
4. Импортируйте `bank.proto` файл
5. Выберите метод и заполните запрос

## Особенности реализации

### Валидация и обработка ошибок

Сервер использует стандартные gRPC status codes:

- `INVALID_ARGUMENT` - невалидные входные данные
- `NOT_FOUND` - ресурс не найден
- `FAILED_PRECONDITION` - недостаточно средств
- `INTERNAL` - внутренняя ошибка сервера

### Interceptors

Реализованы два interceptor'а:

1. **Logging Interceptor** - логирует все входящие запросы и их результаты
2. **Metrics Interceptor** - отслеживает медленные запросы (>1 секунды)

### Graceful Shutdown

Сервер корректно обрабатывает сигналы SIGTERM и SIGINT, завершая активные запросы перед остановкой.

### Конфигурация

Конфигурация загружается из переменных окружения:

- `GRPC_PORT` - порт сервера (по умолчанию: `:50051`)
- `MIN_BALANCE` - минимальный баланс
- `MAX_TRANSACTION_AMOUNT` - максимальная сумма транзакции

## Структура проекта

```
.
├── bank.proto              # Определение protobuf контракта
├── bank.pb.go              # Сгенерированный код для сообщений
├── bank_grpc.pb.go         # Сгенерированный код для gRPC
├── cmd/
│   └── server/
│       └── main.go         # Реализация сервера
├── .env.example            # Пример конфигурации
└── README.md               # Документация
```

## Best Practices

### Для бизнес-аналитиков, работающих с protobuf:

1. **Всегда документируйте поля** - добавляйте комментарии к каждому полю
2. **Используйте enum для ограниченных значений** - вместо строк используйте enum
3. **Reserved поля для обратной совместимости** - резервируйте номера полей при удалении
4. **Well-known types для стандартных данных** - используйте Timestamp, Duration вместо строк
5. **Oneof для условных полей** - когда только одно поле может быть установлено
6. **Repeated для списков** - используйте repeated вместо массивов в строках
7. **Map для ключ-значение** - используйте map для структурированных данных

## Дополнительные ресурсы

- [Protocol Buffers Documentation](https://protobuf.dev/)
- [gRPC Documentation](https://grpc.io/docs/)
- [gRPC Go Quick Start](https://grpc.io/docs/languages/go/quickstart/)

