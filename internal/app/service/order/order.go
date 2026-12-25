package sorder

import (
	"context"
	"time"

	"github.com/gofrs/uuid"

	"github.com/Pak3n/order-service/internal/app/entity"
	"github.com/Pak3n/order-service/internal/app/repository"
	"github.com/Pak3n/order-service/internal/app/service"
)

type srv struct {
	repoOrder repository.Order
}

func NewService(repoOrder repository.Order) service.Order {
	return &srv{repoOrder: repoOrder}
}

func (s *srv) Create(ctx context.Context, req entity.RequestOrderCreate) (entity.Order, error) {
	now := time.Now()
	orderGUID := uuid.Must(uuid.NewV4())

	var totalPrice int64
	items := make([]entity.OrderItem, 0, len(req.Items))

	for _, reqItem := range req.Items {
		itemGUID := uuid.Must(uuid.NewV4())
		totalPrice += int64(reqItem.Quantity) * reqItem.UnitPrice

		items = append(items, entity.OrderItem{
			GUID:        itemGUID,
			OrderGUID:   orderGUID,
			ProductGUID: reqItem.ProductGUID,
			Quantity:    reqItem.Quantity,
			UnitPrice:   reqItem.UnitPrice,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	order := entity.Order{
		GUID:       orderGUID,
		UserGUID:   req.UserGUID,
		TotalPrice: totalPrice,
		Currency:   req.Currency,
		Status:     "pending",
		CreatedAt:  now,
		UpdatedAt:  now,
		Items:      items,
	}

	if err := s.repoOrder.Create(ctx, order); err != nil {
		return entity.Order{}, err
	}

	return order, nil
}

func (s *srv) GetByGUID(ctx context.Context, guid uuid.UUID) (entity.Order, error) {
	return s.repoOrder.GetByGUID(ctx, guid)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestOrderUpdate) (entity.Order, error) {
	var updated entity.Order

	err := s.repoOrder.InsideTx(ctx, func(ctx context.Context) error {
		order, err := s.repoOrder.GetByGUID(ctx, guid)
		if err != nil {
			return err
		}

		order.Status = req.Status
		order.UpdatedAt = time.Now()

		if err := s.repoOrder.Update(ctx, order); err != nil {
			return err
		}

		updated = order
		return nil
	})
	if err != nil {
		return entity.Order{}, err
	}

	return updated, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	return s.repoOrder.InsideTx(ctx, func(ctx context.Context) error {
		_, err := s.repoOrder.GetByGUID(ctx, guid)
		if err != nil {
			return err
		}

		return s.repoOrder.Delete(ctx, guid)
	})
}

func (s *srv) List(ctx context.Context, req entity.RequestOrderList) ([]entity.Order, error) {
	return s.repoOrder.List(ctx, req.Status, req.UserGUID)
}
