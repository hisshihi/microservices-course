package main_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"uuid"

	orderv1 "github.com/hisshihi/microservices-course/shared/pkg/openapi/order/v1"
	"github.com/stretchr/testify/require"

	main "github.com/hisshihi/microservice/order/cmd"
)

func TestOrderStorage_CreateStorage(t *testing.T) {
	storage := main.NewOrderStorage()

	const n = 100
	var counter atomic.Int32

	var wg sync.WaitGroup

	order := orderv1.Order{
		UserUUID:   uuid.New(),
		OrderUUID:  uuid.New(),
		PartUuids:  []uuid.UUID{uuid.New()},
		TotalPrice: 0,
		Status:     orderv1.StatusEnumPENDINGPAYMENT,
	}

	for range n {
		wg.Go(func() {
			counter.Add(1)
			err := storage.CreateOrder(&order)
			require.NoError(t, err)
		})
	}

	wg.Wait()

	if counter.Load() != n {
		t.Fatalf("counter: %d != %d", counter.Load(), n)
	}
}
