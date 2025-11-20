#!/bin/bash

# Примеры команд grpcurl для тестирования банковского сервиса

SERVER="localhost:50051"

echo "=== Получение списка методов ==="
grpcurl -plaintext $SERVER list

echo -e "\n=== Получение статуса сервера ==="
grpcurl -plaintext $SERVER bank.BankService/GetAccountStatus

echo -e "\n=== Создание счета ==="
grpcurl -plaintext -d '{
  "customer_id": "CUST-001",
  "account_type": "CHECKING",
  "currency": "USD",
  "initial_balance": 1000.0
}' $SERVER bank.BankService/CreateAccount

echo -e "\n=== Получение информации о счете ==="
# Замените ACC-1234567890 на реальный account_id из предыдущего ответа
grpcurl -plaintext -d '{
  "account_id": "ACC-1234567890"
}' $SERVER bank.BankService/GetAccount

echo -e "\n=== Получение баланса ==="
grpcurl -plaintext -d '{
  "account_id": "ACC-1234567890"
}' $SERVER bank.BankService/GetBalance

echo -e "\n=== Выполнение перевода ==="
grpcurl -plaintext -d '{
  "from_account_id": "ACC-1234567890",
  "to_account_id": "ACC-0987654321",
  "amount": 100.0,
  "currency": "USD",
  "description": "Test transfer"
}' $SERVER bank.BankService/Transfer

echo -e "\n=== Обработка платежа (карта) ==="
grpcurl -plaintext -d '{
  "account_id": "ACC-1234567890",
  "amount": 50.0,
  "currency": "USD",
  "payment_method": {
    "card_payment": {
      "card_number": "4111111111111111",
      "cardholder_name": "John Doe",
      "cvv": "123"
    }
  }
}' $SERVER bank.BankService/ProcessPayment

echo -e "\n=== Получение списка счетов клиента ==="
grpcurl -plaintext -d '{
  "customer_id": "CUST-001"
}' $SERVER bank.BankService/ListAccounts

echo -e "\n=== Получение истории транзакций ==="
grpcurl -plaintext -d '{
  "account_id": "ACC-1234567890",
  "limit": 10
}' $SERVER bank.BankService/ListTransactions

