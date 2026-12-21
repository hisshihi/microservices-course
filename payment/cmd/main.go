package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"uuid"

	paymentv1 "github.com/hisshihi/microservices-course/shared/pkg/proto/payment/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const grpcAddr = 50052

type PaymentService struct {
	paymentv1.UnimplementedPaymentServiceServer
}

func NewPaymentService() *PaymentService {
	return &PaymentService{}
}

func (s *PaymentService) PayOrder(ctx context.Context, req *paymentv1.PayOrderRequest) (*paymentv1.PayOrderResponse, error) {
	transactionUUID := uuid.New()
	log.Printf("Оплата прошла успешно, transaction_uuid: %s", transactionUUID.String())
	return &paymentv1.PayOrderResponse{TransactionUuid: transactionUUID.String()}, nil
}

func main() {
	ctx := context.Background()
	lc := &net.ListenConfig{}
	lis, err := lc.Listen(ctx, "tcp", fmt.Sprintf(":%d", grpcAddr))
	if err != nil {
		log.Printf("ошибка при создании листенера: %v", err)
		return
	}

	srv := grpc.NewServer()
	service := NewPaymentService()
	paymentv1.RegisterPaymentServiceServer(srv, service)
	reflection.Register(srv)

	go func() {
		log.Printf("запуск gRPC сервера на порту: :%d", grpcAddr)
		err = srv.Serve(lis)
		if err != nil {
			log.Printf("ошибка при запуске сервера: %v", err)
			return
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	log.Println("остановка gRPC сервера")
	srv.GracefulStop()
	log.Println("gRPC сервер остановлен")
}
