package order

import (
	"context"
	"emptyProStruct/internal/domain/order/entities"
	"emptyProStruct/internal/domain/order/fields"
	"emptyProStruct/internal/domain/order/interfaces"
	"emptyProStruct/internal/repository"
	"emptyProStruct/internal/util/transaction"

	"gorm.io/gorm"
)

type OrderQueryFunc func(db *gorm.DB)

type orderRepositoryImpl struct {
	repo *repository.Repository
}

func NewOrderRepository(repo *repository.Repository) interfaces.OrderInterface {
	return &orderRepositoryImpl{repo: repo}
}

func (o *orderRepositoryImpl) TableName() string {
	return "order"
}

func (o *orderRepositoryImpl) Add(ctx context.Context, tx transaction.Transaction, orders []*entities.Order) error {
	var db *gorm.DB
	if tx != nil {
		db = tx.DB().WithContext(ctx)
	} else {
		db = o.repo.DB().WithContext(ctx)
	}
	db = db.Table(o.TableName())
	return db.Create(orders).Error
}

func (o *orderRepositoryImpl) GetListByCond(ctx context.Context, orderCond *fields.OrderCond) ([]entities.Order, error) {
	var orders []entities.Order
	db := o.repo.DB().WithContext(ctx).Table(o.TableName())
	o.buildQueryCond(db, orderCond)
	err := db.Order("id desc").Scan(&orders).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return orders, nil
}

func (o *orderRepositoryImpl) Update(ctx context.Context, tx transaction.Transaction, order *entities.Order, cond map[string]any) error {
	var db *gorm.DB
	if tx != nil {
		db = tx.DB().WithContext(ctx)
	} else {
		db = o.repo.DB().WithContext(ctx)
	}
	db = db.Table(o.TableName())
	return db.Where(cond).Updates(order).Error
}

func (o *orderRepositoryImpl) queryUserID(userID int) OrderQueryFunc {
	return func(db *gorm.DB) {
		if userID > 0 {
			db = db.Where("user_id = ?", userID)
		}
	}
}

func (o *orderRepositoryImpl) queryOrderIDs(orderIDs []string) OrderQueryFunc {
	return func(db *gorm.DB) {
		if len(orderIDs) > 0 {
			db = db.Where("order_id IN (?)", orderIDs)
		}
	}
}

func (o *orderRepositoryImpl) queryProductIDs(productIDs []int) OrderQueryFunc {
	return func(db *gorm.DB) {
		if len(productIDs) > 0 {
			db = db.Where("product_id IN (?)", productIDs)
		}
	}
}

func (o *orderRepositoryImpl) queryCreateTime(createTime []string) OrderQueryFunc {
	return func(db *gorm.DB) {
		if len(createTime) > 0 {
			db = db.Where("create_time >= ? AND create_time < ?", createTime[0], createTime[1])
		}
	}
}

func (o *orderRepositoryImpl) queryUpdateTime(updateTime []string) OrderQueryFunc {
	return func(db *gorm.DB) {
		if len(updateTime) > 0 {
			db = db.Where("update_time >= ? AND update_time < ?", updateTime[0], updateTime[1])
		}
	}
}

func (o *orderRepositoryImpl) queryPage(page, size int) OrderQueryFunc {
	return func(db *gorm.DB) {
		if page > 0 && size > 0 {
			db = db.Offset((page - 1) * size).Limit(size)
		}
	}
}

func (o *orderRepositoryImpl) buildQueryCond(db *gorm.DB, cond *fields.OrderCond) {
	funcs := []OrderQueryFunc{
		o.queryUserID(cond.UserID),
		o.queryOrderIDs(cond.OrderIDs),
		o.queryProductIDs(cond.ProductIDs),
		o.queryCreateTime(cond.CreateTime),
		o.queryUpdateTime(cond.UpdateTime),
		o.queryPage(cond.Page, cond.Size),
	}
	// 依次将查询条件作用到 db
	for _, f := range funcs {
		f(db)
	}
}
