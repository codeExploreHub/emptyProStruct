package interfaces

import (
	"context"
	"emptyProStruct/internal/domain/order/entities"
	"emptyProStruct/internal/domain/order/fields"
	"emptyProStruct/internal/util/transaction"
)

type OrderInterface interface {
	GetListByCond(ctx context.Context, orderCond *fields.OrderCond) ([]entities.Order, error)
	Add(ctx context.Context, tx transaction.Transaction, orders []*entities.Order) error
	Update(ctx context.Context, tx transaction.Transaction, order *entities.Order, cond map[string]any) error
}
