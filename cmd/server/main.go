package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	pb "example.com/grpc-practice" // Импорт сгенерированного кода (ваш package bank)
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Конфигурация сервера
type Config struct {
	Port                 string
	MinBalance           float64
	MaxTransactionAmount float64
}

// Загрузка конфигурации из переменных окружения
func loadConfig() *Config {
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = ":50051"
	}
	if port[0] != ':' {
		port = ":" + port
	}

	return &Config{
		Port:                 port,
		MinBalance:           0.0,       // Можно настроить через env
		MaxTransactionAmount: 1000000.0, // Можно настроить через env
	}
}

// Interceptor для логирования запросов
func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()

	// Логируем входящий запрос
	log.Printf("Incoming request: method=%s", info.FullMethod)

	// Выполняем обработчик
	resp, err := handler(ctx, req)

	// Логируем результат
	duration := time.Since(start)
	if err != nil {
		log.Printf("Request failed: method=%s, duration=%v, error=%v", info.FullMethod, duration, err)
	} else {
		log.Printf("Request completed: method=%s, duration=%v", info.FullMethod, duration)
	}

	return resp, err
}

// Interceptor для метрик (упрощенная версия)
func metricsInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()

	resp, err := handler(ctx, req)

	duration := time.Since(start)

	// В реальном приложении здесь бы отправлялись метрики в Prometheus
	// Для демонстрации просто логируем
	if duration > time.Second {
		log.Printf("SLOW REQUEST: method=%s, duration=%v", info.FullMethod, duration)
	}

	return resp, err
}

// In-memory хранилище для демонстрации
type BankServer struct {
	pb.UnimplementedBankServiceServer // Для обратной совместимости

	// Хранилища данных
	accounts     map[string]*pb.Account
	transactions map[string]*pb.Transaction
	mu           sync.RWMutex // Мьютекс для потокобезопасности
}

// Инициализация нового сервера
func NewBankServer() *BankServer {
	return &BankServer{
		accounts:     make(map[string]*pb.Account),
		transactions: make(map[string]*pb.Transaction),
	}
}

// ========== Unary RPC методы ==========

// GetAccount - получить информацию о счете
func (s *BankServer) GetAccount(ctx context.Context, req *pb.GetAccountRequest) (*pb.GetAccountResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	accountID := req.GetAccountId()
	if accountID == "" {
		return nil, status.Error(codes.InvalidArgument, "account_id is required")
	}

	account, exists := s.accounts[accountID]
	if !exists {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("account %s not found", accountID))
	}

	log.Printf("GetAccount called for account_id: %s", accountID)
	return &pb.GetAccountResponse{Account: account}, nil
}

// GetBalance - получить баланс счета
func (s *BankServer) GetBalance(ctx context.Context, req *pb.GetBalanceRequest) (*pb.GetBalanceResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	accountID := req.GetAccountId()
	if accountID == "" {
		return nil, status.Error(codes.InvalidArgument, "account_id is required")
	}

	account, exists := s.accounts[accountID]
	if !exists {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("account %s not found", accountID))
	}

	// Создаем map с балансами по валютам (пример использования map)
	balancesByCurrency := map[string]float64{
		account.GetCurrency().String(): account.GetBalance(),
	}

	log.Printf("GetBalance called for account_id: %s, balance: %.2f", accountID, account.GetBalance())
	return &pb.GetBalanceResponse{
		AccountId:          accountID,
		Balance:            account.GetBalance(),
		Currency:           account.GetCurrency(),
		BalancesByCurrency: balancesByCurrency,
	}, nil
}

// CreateAccount - создать новый счет
func (s *BankServer) CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountResponse, error) {
	// Валидация входных данных
	if req.GetCustomerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "customer_id is required")
	}
	if req.GetAccountType() == pb.AccountType_ACCOUNT_TYPE_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "account_type is required")
	}
	if req.GetCurrency() == pb.Currency_CURRENCY_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "currency is required")
	}
	if req.GetInitialBalance() < 0 {
		return nil, status.Error(codes.InvalidArgument, "initial_balance must be non-negative")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Генерируем уникальный ID счета
	accountID := fmt.Sprintf("ACC-%d", time.Now().UnixNano())

	account := &pb.Account{
		AccountId:   accountID,
		CustomerId:  req.GetCustomerId(),
		AccountType: req.GetAccountType(),
		Currency:    req.GetCurrency(),
		Balance:     req.GetInitialBalance(),
		CreatedAt:   timestamppb.Now(),
		IsActive:    true,
	}

	s.accounts[accountID] = account

	log.Printf("CreateAccount called: account_id=%s, customer_id=%s, type=%s, balance=%.2f",
		accountID, req.GetCustomerId(), req.GetAccountType().String(), req.GetInitialBalance())

	return &pb.CreateAccountResponse{Account: account}, nil
}

// GetTransaction - получить информацию о транзакции
func (s *BankServer) GetTransaction(ctx context.Context, req *pb.GetTransactionRequest) (*pb.GetTransactionResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	transactionID := req.GetTransactionId()
	if transactionID == "" {
		return nil, status.Error(codes.InvalidArgument, "transaction_id is required")
	}

	transaction, exists := s.transactions[transactionID]
	if !exists {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("transaction %s not found", transactionID))
	}

	log.Printf("GetTransaction called for transaction_id: %s", transactionID)
	return &pb.GetTransactionResponse{Transaction: transaction}, nil
}

// GetAccountStatus - получить статус сервера
func (s *BankServer) GetAccountStatus(ctx context.Context, empty *emptypb.Empty) (*pb.GetBalanceResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	log.Printf("GetAccountStatus called")

	return &pb.GetBalanceResponse{
		AccountId:          "SERVER",
		Balance:            float64(len(s.accounts)),
		Currency:           pb.Currency_USD,
		BalancesByCurrency: map[string]float64{"accounts_count": float64(len(s.accounts))},
	}, nil
}

// ProcessPayment - обработать платеж
func (s *BankServer) ProcessPayment(ctx context.Context, req *pb.ProcessPaymentRequest) (*pb.ProcessPaymentResponse, error) {
	// Валидация
	if req.GetAccountId() == "" {
		return nil, status.Error(codes.InvalidArgument, "account_id is required")
	}
	if req.GetAmount() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be positive")
	}
	if req.GetPaymentMethod() == nil {
		return nil, status.Error(codes.InvalidArgument, "payment_method is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	account, exists := s.accounts[req.GetAccountId()]
	if !exists {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("account %s not found", req.GetAccountId()))
	}

	// Проверка достаточности средств
	if account.GetBalance() < req.GetAmount() {
		return nil, status.Error(codes.FailedPrecondition, "insufficient funds")
	}

	// Списываем средства
	account.Balance -= req.GetAmount()

	// Создаем транзакцию
	transactionID := fmt.Sprintf("TXN-%d", time.Now().UnixNano())
	transaction := &pb.Transaction{
		TransactionId:      transactionID,
		AccountId:          req.GetAccountId(),
		TransactionType:    pb.TransactionType_WITHDRAWAL,
		Amount:             req.GetAmount(),
		Currency:           req.GetCurrency(),
		Status:             pb.TransactionStatus_COMPLETED,
		CreatedAt:          timestamppb.Now(),
		ProcessedAt:        timestamppb.Now(),
		ProcessingDuration: durationpb.New(time.Millisecond * 100),
		Details: &pb.TransactionDetails{
			Description: "Payment processed",
			Metadata:    map[string]string{"payment_method": "processed"},
		},
	}

	s.transactions[transactionID] = transaction

	log.Printf("ProcessPayment: transaction_id=%s, account_id=%s, amount=%.2f",
		transactionID, req.GetAccountId(), req.GetAmount())

	return &pb.ProcessPaymentResponse{
		TransactionId: transactionID,
		Status:        pb.TransactionStatus_COMPLETED,
	}, nil
}

// Transfer - выполнить перевод
func (s *BankServer) Transfer(ctx context.Context, req *pb.TransferRequest) (*pb.TransferResponse, error) {
	// Валидация
	if req.GetFromAccountId() == "" {
		return nil, status.Error(codes.InvalidArgument, "from_account_id is required")
	}
	if req.GetToAccountId() == "" {
		return nil, status.Error(codes.InvalidArgument, "to_account_id is required")
	}
	if req.GetAmount() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be positive")
	}
	if req.GetFromAccountId() == req.GetToAccountId() {
		return nil, status.Error(codes.InvalidArgument, "from_account_id and to_account_id must be different")
	}

	startTime := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	fromAccount, exists := s.accounts[req.GetFromAccountId()]
	if !exists {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("from_account %s not found", req.GetFromAccountId()))
	}

	toAccount, exists := s.accounts[req.GetToAccountId()]
	if !exists {
		return nil, status.Error(codes.NotFound, fmt.Sprintf("to_account %s not found", req.GetToAccountId()))
	}

	// Проверка достаточности средств
	if fromAccount.GetBalance() < req.GetAmount() {
		return nil, status.Error(codes.FailedPrecondition, "insufficient funds")
	}

	// Выполняем перевод
	fromAccount.Balance -= req.GetAmount()
	toAccount.Balance += req.GetAmount()

	// Создаем транзакцию
	transactionID := fmt.Sprintf("TXN-%d", time.Now().UnixNano())
	processingDuration := time.Since(startTime)

	transaction := &pb.Transaction{
		TransactionId:      transactionID,
		AccountId:          req.GetFromAccountId(),
		TransactionType:    pb.TransactionType_TRANSFER,
		Amount:             req.GetAmount(),
		Currency:           req.GetCurrency(),
		Status:             pb.TransactionStatus_COMPLETED,
		CreatedAt:          timestamppb.Now(),
		ProcessedAt:        timestamppb.Now(),
		ProcessingDuration: durationpb.New(processingDuration),
		Details: &pb.TransactionDetails{
			Description:     req.GetDescription(),
			ReferenceNumber: transactionID,
			Metadata:        map[string]string{"to_account": req.GetToAccountId()},
		},
	}

	s.transactions[transactionID] = transaction

	log.Printf("Transfer: transaction_id=%s, from=%s, to=%s, amount=%.2f, duration=%v",
		transactionID, req.GetFromAccountId(), req.GetToAccountId(), req.GetAmount(), processingDuration)

	return &pb.TransferResponse{
		TransactionId:  transactionID,
		Status:         pb.TransactionStatus_COMPLETED,
		ProcessingTime: durationpb.New(processingDuration),
	}, nil
}

// ListAccounts - получить список счетов клиента
func (s *BankServer) ListAccounts(ctx context.Context, req *pb.ListAccountsRequest) (*pb.ListAccountsResponse, error) {
	if req.GetCustomerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "customer_id is required")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var accounts []*pb.Account
	for _, account := range s.accounts {
		if account.GetCustomerId() == req.GetCustomerId() {
			accounts = append(accounts, account)
		}
	}

	log.Printf("ListAccounts called for customer_id: %s, found %d accounts", req.GetCustomerId(), len(accounts))

	return &pb.ListAccountsResponse{
		Accounts:   accounts, // Пример использования repeated
		TotalCount: int32(len(accounts)),
	}, nil
}

// GetAllAccounts - получить все существующие аккаунты
func (s *BankServer) GetAllAccounts(ctx context.Context, empty *emptypb.Empty) (*pb.ListAccountsResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var accounts []*pb.Account
	for _, account := range s.accounts {
		accounts = append(accounts, account)
	}

	log.Printf("GetAllAccounts called, found %d accounts", len(accounts))

	return &pb.ListAccountsResponse{
		Accounts:   accounts, // Все аккаунты в системе
		TotalCount: int32(len(accounts)),
	}, nil
}

// ListTransactions - получить историю транзакций
func (s *BankServer) ListTransactions(ctx context.Context, req *pb.ListTransactionsRequest) (*pb.ListTransactionsResponse, error) {
	if req.GetAccountId() == "" {
		return nil, status.Error(codes.InvalidArgument, "account_id is required")
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var transactions []*pb.Transaction
	limit := int(req.GetLimit())
	if limit <= 0 {
		limit = 100 // Дефолтный лимит
	}

	count := 0
	for _, transaction := range s.transactions {
		if transaction.GetAccountId() == req.GetAccountId() {
			transactions = append(transactions, transaction)
			count++
			if count >= limit {
				break
			}
		}
	}

	log.Printf("ListTransactions called for account_id: %s, found %d transactions", req.GetAccountId(), len(transactions))

	return &pb.ListTransactionsResponse{
		Transactions: transactions, // Пример использования repeated
		TotalCount:   int32(len(transactions)),
	}, nil
}

// ========== Server-side Streaming RPC методы ==========

// StreamTransactions - поток транзакций
func (s *BankServer) StreamTransactions(req *pb.ListTransactionsRequest, stream pb.BankService_StreamTransactionsServer) error {
	if req.GetAccountId() == "" {
		return status.Error(codes.InvalidArgument, "account_id is required")
	}

	s.mu.RLock()
	transactions := make([]*pb.Transaction, 0)
	for _, txn := range s.transactions {
		if txn.GetAccountId() == req.GetAccountId() {
			transactions = append(transactions, txn)
		}
	}
	s.mu.RUnlock()

	log.Printf("StreamTransactions started for account_id: %s, total: %d", req.GetAccountId(), len(transactions))

	// Отправляем транзакции потоком
	for i, txn := range transactions {
		if err := stream.Send(txn); err != nil {
			log.Printf("Error sending transaction: %v", err)
			return err
		}
		log.Printf("Sent transaction %d/%d: %s", i+1, len(transactions), txn.GetTransactionId())
		time.Sleep(100 * time.Millisecond) // Имитация задержки
	}

	return nil
}

// StreamAccountUpdates - поток обновлений баланса
func (s *BankServer) StreamAccountUpdates(req *pb.GetBalanceRequest, stream pb.BankService_StreamAccountUpdatesServer) error {
	if req.GetAccountId() == "" {
		return status.Error(codes.InvalidArgument, "account_id is required")
	}

	log.Printf("StreamAccountUpdates started for account_id: %s", req.GetAccountId())

	// Отправляем обновления каждые 2 секунды
	for i := 0; i < 5; i++ {
		s.mu.RLock()
		account, exists := s.accounts[req.GetAccountId()]
		s.mu.RUnlock()

		if !exists {
			return status.Error(codes.NotFound, fmt.Sprintf("account %s not found", req.GetAccountId()))
		}

		balancesByCurrency := map[string]float64{
			account.GetCurrency().String(): account.GetBalance(),
		}

		response := &pb.GetBalanceResponse{
			AccountId:          req.GetAccountId(),
			Balance:            account.GetBalance(),
			Currency:           account.GetCurrency(),
			BalancesByCurrency: balancesByCurrency,
		}

		if err := stream.Send(response); err != nil {
			log.Printf("Error sending update: %v", err)
			return err
		}

		log.Printf("Sent balance update %d: %.2f", i+1, account.GetBalance())
		time.Sleep(2 * time.Second)
	}

	return nil
}

// ========== Client-side Streaming RPC методы ==========

// BatchTransfer - массовый перевод
func (s *BankServer) BatchTransfer(stream pb.BankService_BatchTransferServer) error {
	var totalTransferred float64
	var successCount, failCount int32

	log.Printf("BatchTransfer started")

	for {
		req, err := stream.Recv()
		if err != nil {
			// Поток завершен
			break
		}

		// Обрабатываем каждый перевод
		ctx := stream.Context()
		response, err := s.Transfer(ctx, req)

		if err != nil {
			failCount++
			log.Printf("BatchTransfer: failed to process transfer: %v", err)
		} else {
			successCount++
			totalTransferred += req.GetAmount()
			log.Printf("BatchTransfer: processed transfer %s, amount: %.2f", response.GetTransactionId(), req.GetAmount())
		}
	}

	log.Printf("BatchTransfer completed: success=%d, failed=%d, total=%.2f", successCount, failCount, totalTransferred)

	// Отправляем финальный ответ
	return stream.SendAndClose(&pb.TransferResponse{
		TransactionId:  fmt.Sprintf("BATCH-%d", time.Now().UnixNano()),
		Status:         pb.TransactionStatus_COMPLETED,
		ProcessingTime: durationpb.New(time.Second),
	})
}

// BatchCreateAccounts - массовое создание счетов
func (s *BankServer) BatchCreateAccounts(stream pb.BankService_BatchCreateAccountsServer) error {
	var createdCount int32

	log.Printf("BatchCreateAccounts started")

	for {
		req, err := stream.Recv()
		if err != nil {
			// Поток завершен
			break
		}

		// Создаем каждый счет
		ctx := stream.Context()
		response, err := s.CreateAccount(ctx, req)

		if err != nil {
			log.Printf("BatchCreateAccounts: failed to create account: %v", err)
		} else {
			createdCount++
			log.Printf("BatchCreateAccounts: created account %s", response.GetAccount().GetAccountId())
		}
	}

	log.Printf("BatchCreateAccounts completed: created %d accounts", createdCount)

	// Возвращаем последний созданный счет (или пустой)
	return stream.SendAndClose(&pb.CreateAccountResponse{})
}

// ========== Bidirectional Streaming RPC методы ==========

// RealTimeMonitoring - мониторинг транзакций в реальном времени
func (s *BankServer) RealTimeMonitoring(stream pb.BankService_RealTimeMonitoringServer) error {
	log.Printf("RealTimeMonitoring started")

	// Канал для получения фильтров от клиента
	filterChan := make(chan *pb.GetTransactionRequest, 10)

	// Горутина для чтения фильтров от клиента
	go func() {
		for {
			req, err := stream.Recv()
			if err != nil {
				close(filterChan)
				return
			}
			filterChan <- req
			log.Printf("RealTimeMonitoring: received filter for transaction_id: %s", req.GetTransactionId())
		}
	}()

	// Отправляем транзакции, соответствующие фильтрам
	for filter := range filterChan {
		s.mu.RLock()
		transaction, exists := s.transactions[filter.GetTransactionId()]
		s.mu.RUnlock()

		if exists {
			if err := stream.Send(transaction); err != nil {
				log.Printf("Error sending transaction: %v", err)
				return err
			}
			log.Printf("RealTimeMonitoring: sent transaction %s", transaction.GetTransactionId())
		}
	}

	return nil
}

// FraudDetection - обнаружение мошенничества
func (s *BankServer) FraudDetection(stream pb.BankService_FraudDetectionServer) error {
	log.Printf("FraudDetection started")

	for {
		transaction, err := stream.Recv()
		if err != nil {
			// Поток завершен
			break
		}

		// Простая проверка на мошенничество (сумма > 10000)
		isFraud := transaction.GetAmount() > 10000

		if isFraud {
			transaction.Status = pb.TransactionStatus_FAILED
			transaction.Details = &pb.TransactionDetails{
				Description: "Fraud detected: amount exceeds threshold",
				Metadata:    map[string]string{"fraud_check": "failed", "reason": "high_amount"},
			}
			log.Printf("FraudDetection: fraud detected for transaction %s, amount: %.2f",
				transaction.GetTransactionId(), transaction.GetAmount())
		} else {
			transaction.Status = pb.TransactionStatus_COMPLETED
			transaction.Details = &pb.TransactionDetails{
				Description: "Transaction approved",
				Metadata:    map[string]string{"fraud_check": "passed"},
			}
			log.Printf("FraudDetection: transaction %s approved, amount: %.2f",
				transaction.GetTransactionId(), transaction.GetAmount())
		}

		// Отправляем результат обратно
		if err := stream.Send(transaction); err != nil {
			log.Printf("Error sending fraud detection result: %v", err)
			return err
		}
	}

	return nil
}

func main() {
	// Загружаем конфигурацию
	config := loadConfig()

	// Открываем TCP-порт
	lis, err := net.Listen("tcp", config.Port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Создаем новый gRPC-сервер с interceptors
	s := grpc.NewServer(
		grpc.UnaryInterceptor(func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
			// Применяем оба interceptor'а
			return metricsInterceptor(ctx, req, info, func(ctx context.Context, req interface{}) (interface{}, error) {
				return loggingInterceptor(ctx, req, info, handler)
			})
		}),
	)

	// Создаем и регистрируем банковский сервер
	bankServer := NewBankServer()
	pb.RegisterBankServiceServer(s, bankServer)

	log.Printf("Bank Server listening at %v", lis.Addr())
	log.Printf("Configuration: port=%s, min_balance=%.2f, max_transaction=%.2f",
		config.Port, config.MinBalance, config.MaxTransactionAmount)

	// Канал для graceful shutdown
	errChan := make(chan error, 1)

	// Запускаем сервер в горутине
	go func() {
		if err := s.Serve(lis); err != nil {
			errChan <- fmt.Errorf("server error: %v", err)
		}
	}()

	// Обработка сигналов для graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errChan:
		log.Fatalf("Server error: %v", err)
	case sig := <-sigChan:
		log.Printf("Received signal: %v, initiating graceful shutdown...", sig)

		// Graceful shutdown: останавливаем прием новых запросов
		s.GracefulStop()

		log.Printf("Server stopped gracefully")
	}
}
