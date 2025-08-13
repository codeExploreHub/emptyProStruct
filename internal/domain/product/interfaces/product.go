package interfaces

import (
	"context"
	"emptyProStruct/internal/domain/product/entities"
	"emptyProStruct/internal/domain/product/fields"
)

type ProductInterface interface {
	GetListByCond(ctx context.Context, product *fields.ProductCond) ([]entities.Product, error)
}
