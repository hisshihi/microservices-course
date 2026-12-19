package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	inventoryv1 "github.com/hisshihi/microservices-course/shared/pkg/proto/inventory/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const grpcAddr = 50051

var (
	part1Price    = 100
	part1Quantity = 10
	part2Price    = 50
	part2Quantity = 3
	part3Price    = 75
	part3Quantity = 5
)

const (
	fuelType = "fuel_type"
	turbo    = "turbo"
)

type InventoryService struct {
	inventoryv1.UnimplementedInventoryServiceServer

	mu   sync.RWMutex
	part map[string]*inventoryv1.Part
}

func NewInventoryService() *InventoryService {
	parts := make(map[string]*inventoryv1.Part, 3)
	partUUID1 := "e78640b4-9597-454b-8582-40e09bc2567f"
	partUUID2 := "f0d79adc-3d7f-4a26-b491-925ed4fcd261"
	partUUID3 := "edfd3c42-ef2f-4aa9-8811-73e4c517d1f7"

	part1 := &inventoryv1.Part{
		Uuid:          partUUID1,
		Name:          "Trubo Engine",
		Description:   "Супер крутой двигатель 3000",
		Category:      inventoryv1.Category_CATEGORY_ENGINE,
		Tags:          []string{"engine", turbo, "russia"},
		Price:         float64(part1Price),
		StockQuantity: int64(part1Quantity),
		Dimensions:    &inventoryv1.Dimensions{Length: float64(10), Width: float64(20), Height: float64(11), Weight: float64(30)},
		Manufacturer:  &inventoryv1.Manufacturer{Name: "Russian Engine", Country: "Russia", Website: "https://russian-space.ru"},
		CreatedAt:     timestamppb.New(time.Now().UTC()),
		UpdatedAt:     timestamppb.New(time.Now().UTC()),
		Metadata: map[string]*inventoryv1.Value{
			fuelType:     {Value: &inventoryv1.Value_StringValue{StringValue: "hydrogen"}},
			"power":      {Value: &inventoryv1.Value_Int64Value{Int64Value: 3000}},
			"efficiency": {Value: &inventoryv1.Value_DoubleValue{DoubleValue: 0.95}},
			turbo:        {Value: &inventoryv1.Value_BoolValue{BoolValue: true}},
		},
	}

	part2 := &inventoryv1.Part{
		Uuid:          partUUID2,
		Category:      inventoryv1.Category_CATEGORY_FUEL,
		Name:          "Топливо среднячок",
		Description:   "Обычное топливо",
		Price:         float64(part2Price),
		StockQuantity: int64(part2Quantity),
		Tags:          []string{"fuel", "basic", "low_price"},
		Dimensions: &inventoryv1.Dimensions{
			Length: 5,
			Width:  5,
			Height: 10,
			Weight: 15,
		},
		Manufacturer: &inventoryv1.Manufacturer{
			Name:    "Space Fuel",
			Country: "USA",
			Website: "https://space-fuel.example.com",
		},
		CreatedAt: timestamppb.New(time.Now().UTC()),
		UpdatedAt: timestamppb.New(time.Now().UTC()),
		Metadata: map[string]*inventoryv1.Value{
			fuelType:    {Value: &inventoryv1.Value_StringValue{StringValue: "hydrogen"}},
			"volume":    {Value: &inventoryv1.Value_Int64Value{Int64Value: 100}},
			"purity":    {Value: &inventoryv1.Value_DoubleValue{DoubleValue: 0.98}},
			"flammable": {Value: &inventoryv1.Value_BoolValue{BoolValue: true}},
		},
	}

	part3 := &inventoryv1.Part{
		Uuid:          partUUID3,
		Category:      inventoryv1.Category_CATEGORY_ENGINE,
		Name:          "Basic Engine",
		Description:   "Базовый двигатель без турбонаддува",
		Price:         float64(part3Price),
		StockQuantity: int64(part3Quantity),
		Tags:          []string{"engine", "basic", "low_price", "russia"},
		Dimensions: &inventoryv1.Dimensions{
			Length: 8,
			Width:  15,
			Height: 10,
			Weight: 20,
		},
		Manufacturer: &inventoryv1.Manufacturer{
			Name:    "China engine",
			Country: "China",
			Website: "https://china-space.ru",
		},
		CreatedAt: timestamppb.New(time.Now().UTC()),
		UpdatedAt: timestamppb.New(time.Now().UTC()),
		Metadata: map[string]*inventoryv1.Value{
			fuelType:     {Value: &inventoryv1.Value_StringValue{StringValue: "methane"}},
			"power":      {Value: &inventoryv1.Value_Int64Value{Int64Value: 1500}},
			"efficiency": {Value: &inventoryv1.Value_DoubleValue{DoubleValue: 0.80}},
			turbo:        {Value: &inventoryv1.Value_BoolValue{BoolValue: false}},
		},
	}

	parts[partUUID1] = part1
	parts[partUUID2] = part2
	parts[partUUID3] = part3

	return &InventoryService{
		mu:                                  sync.RWMutex{},
		part:                                parts,
		UnimplementedInventoryServiceServer: inventoryv1.UnimplementedInventoryServiceServer{},
	}
}

func (s *InventoryService) getAllParts() []*inventoryv1.Part {
	parts := make([]*inventoryv1.Part, 0, len(s.part))
	for _, part := range s.part {
		parts = append(parts, part)
	}
	return parts
}

func (s *InventoryService) filterParts(uuids, tags, names, manufactureCountires []string, categories []inventoryv1.Category) []*inventoryv1.Part {
	parts := make([]*inventoryv1.Part, 0, len(s.part))
	for k, v := range s.part {
		if len(uuids) > 0 {
			if slices.Contains(uuids, k) {
				parts = checkUnique(v, parts)
			}
		}

		if len(tags) > 0 {
			for _, tag := range tags {
				if slices.Contains(v.GetTags(), tag) {
					parts = checkUnique(v, parts)
				}
			}
		}

		if len(names) > 0 {
			for _, name := range names {
				if strings.EqualFold(v.GetName(), name) {
					parts = checkUnique(v, parts)
				}
			}
		}

		if len(categories) > 0 {
			for _, category := range categories {
				if v.GetCategory() == category {
					parts = checkUnique(v, parts)
				}
			}
		}

		if len(manufactureCountires) > 0 {
			for _, country := range manufactureCountires {
				if strings.EqualFold(country, v.GetManufacturer().GetCountry()) {
					parts = checkUnique(v, parts)
				}
			}
		}
	}

	return parts
}

func checkUnique(part *inventoryv1.Part, parts []*inventoryv1.Part) []*inventoryv1.Part {
	if !slices.Contains(parts, part) {
		parts = append(parts, part)
	}
	return parts
}

func (s *InventoryService) GetPart(_ context.Context, req *inventoryv1.GetPartRequest) (*inventoryv1.GetPartResponse, error) {
	s.mu.RLock()
	part, ok := s.part[req.GetUuid()]
	s.mu.RUnlock()

	if !ok {
		return nil, status.Errorf(codes.NotFound, "деталь %s не найдена", req.GetUuid())
	}

	return &inventoryv1.GetPartResponse{Part: part}, nil
}

func (s *InventoryService) ListParts(_ context.Context, req *inventoryv1.ListPartsRequest) (*inventoryv1.ListPartsResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	filter := req.GetFilter()
	if filter == nil || (len(filter.GetCategories()) == 0 &&
		len(filter.GetManufacturerCountries()) == 0 &&
		len(filter.GetNames()) == 0 &&
		len(filter.GetTags()) == 0 &&
		len(filter.GetUuids()) == 0) {
		return &inventoryv1.ListPartsResponse{
			Parts: s.getAllParts(),
		}, nil
	}

	parts := s.filterParts(filter.GetUuids(), filter.GetTags(), filter.GetNames(), filter.GetManufacturerCountries(), filter.GetCategories())

	return &inventoryv1.ListPartsResponse{Parts: parts}, nil
}

func main() {
	ctx := context.Background()

	lc := &net.ListenConfig{}
	lis, err := lc.Listen(ctx, "tcp", fmt.Sprintf(":%d", grpcAddr))
	if err != nil {
		log.Printf("ошибка при создании листенера: %v\n", err)
		return
	}

	s := grpc.NewServer()

	service := NewInventoryService()
	inventoryv1.RegisterInventoryServiceServer(s, service)
	// позваляет узнать клиенту, какие gRPC методы реализованы
	reflection.Register(s)

	go func() {
		log.Printf("запуск сервера на порту: %d\n", grpcAddr)
		err = s.Serve(lis)
		if err != nil {
			log.Printf("ошибка запуска gRPC сервера: %v", err)
			return
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("остановка gRPC сервера")
	s.GracefulStop()
	log.Println("gRPC сервер остановлен")
}
