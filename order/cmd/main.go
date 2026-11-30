package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	"uuid"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	guuid "github.com/google/uuid"
	orderv1 "github.com/hisshihi/microservices-course/shared/pkg/openapi/order/v1"
)

var ErrOrderNotFound = errors.New("order not found")

const (
	httpAddr          = "8080"
	readHeaderTimeout = 5 * time.Second
	serverTimeout     = 10 * time.Second
	shutdownTimeout   = 5 * time.Second
)

type Status string

const (
	PendingPayment Status = "PENDING_PAYMENT"
	Paid           Status = "PAID"
	Cancelled      Status = "CANCELLED"
)

func (s Status) String() string {
	return string(s)
}

type PaymentMethod string

const (
	Unknown       PaymentMethod = "UNKNOWN"
	Card          PaymentMethod = "CARD"
	SBP           PaymentMethod = "SBP"
	CreditCard    PaymentMethod = "CREDIT_CARD"
	InvestorMoney PaymentMethod = "INVESTOR_MONEY"
)

func (s PaymentMethod) String() string {
	return string(s)
}

type Order struct {
	UserUUID        uuid.UUID      `json:"user_uuid"`
	OrderUUID       uuid.UUID      `json:"order_uuid"`
	PartUUIDs       []uuid.UUID    `json:"part_uuids"`
	TotalPrice      float64        `json:"total_price"`
	TransactionUUID *uuid.UUID     `json:"transaction_uuid"` // Только если оплачено
	PaymentMethod   *PaymentMethod `json:"payment_method"`
	Status          Status         `json:"status"`
}

type OrderStorage struct {
	mu    sync.RWMutex
	order map[string]*Order
}

func NewOrderStorage() *OrderStorage {
	return &OrderStorage{
		order: make(map[string]*Order),
	}
}

func (s *OrderStorage) CreateOrder(order *Order) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.order[order.OrderUUID.String()] = order
	return nil
}

func (s *OrderStorage) GetOrder(orderID string) (*Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	order, ok := s.order[orderID]
	if !ok {
		return nil, ErrOrderNotFound
	}
	return order, nil
}

type OrderHandler struct {
	orderStorage *OrderStorage
}

func NewOrderHandler(orderStorage *OrderStorage) *OrderHandler {
	return &OrderHandler{orderStorage: orderStorage}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (orderv1.CreateOrderRes, error) {
	orderUUID := uuid.New()

	partUUIDs := make([]uuid.UUID, 0, len(req.PartUuids))
	for _, part := range req.PartUuids {
		partUUIDs = append(partUUIDs, uuid.UUID(part))
	}

	order := Order{
		UserUUID:  uuid.UUID(req.UserUUID),
		OrderUUID: orderUUID,
		PartUUIDs: partUUIDs,
		Status:    PendingPayment,
	}

	err := h.orderStorage.CreateOrder(&order)
	if err != nil {
		return &orderv1.CreateOrderInternalError{
			Code:    "invalid_create_order",
			Message: "При создании заказа возникла ошибка. Пожалуйста, попробуйте позже или обратитесь в поддержку",
		}, nil
	}

	return &orderv1.CreateOrderResponse{
		OrderUUID:  orderUUID.String(),
		TotalPrice: 0, // TODO: временно
	}, nil
}

func (h *OrderHandler) GetOrderByUUID(ctx context.Context, params orderv1.GetOrderByUUIDParams) (orderv1.GetOrderByUUIDRes, error) {
	order, err := h.orderStorage.GetOrder(params.OrderUUID.String())
	if err != nil {
		return &orderv1.GetOrderNotFound{Code: "order_not_found", Message: "Заказ не найден"}, nil
	}

	partUUIDs := make([]guuid.UUID, 0, len(order.PartUUIDs))
	for _, part := range order.PartUUIDs {
		partUUIDs = append(partUUIDs, guuid.UUID(part))
	}

	return &orderv1.Order{
		UserUUID:        guuid.UUID(order.UserUUID),
		OrderUUID:       guuid.UUID(order.OrderUUID),
		TotalPrice:      float32(order.TotalPrice),
		TransactionUUID: orderv1.OptUUID{Set: false},
		Status:          orderv1.StatusEnum(order.Status),
		PartUuids:       partUUIDs,
	}, nil
}

func (h *OrderHandler) NewError(_ context.Context, err error) *orderv1.GenericErrorStatusCode {
	return &orderv1.GenericErrorStatusCode{
		StatusCode: http.StatusInternalServerError,
		Response: orderv1.GenericError{
			Code:    orderv1.NewOptString("internal_error"),
			Message: orderv1.NewOptString(fmt.Sprintf("Ошибка при выполнении запроса: %v", err)),
		},
	}
}

func main() {
	storage := NewOrderStorage()

	handler := NewOrderHandler(storage)

	orderServer, err := orderv1.NewServer(handler)
	if err != nil {
		log.Fatalf("ошибка при создании сервера openAPI: %v", err)
	}

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(serverTimeout))

	r.Mount("/", orderServer)

	server := &http.Server{
		Addr:              net.JoinHostPort("localhost", httpAddr),
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	go func() {
		log.Printf("запуск сервера на %s", server.Addr)
		if srvErr := server.ListenAndServe(); srvErr != nil && !errors.Is(srvErr, http.ErrServerClosed) {
			log.Printf("ошибка запуска сервера: %v", srvErr)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit

	log.Println("Завершение работы")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err = server.Shutdown(ctx)
	if err != nil {
		log.Printf("ошибка при завершении работы сервера: %v", err)
	}
	log.Println("Сервер успешно остановлен")
}
