package service

import (
	"context"
	"emptyProStruct/internal/domain/order/fields"
	"emptyProStruct/internal/domain/order/interfaces"
	"emptyProStruct/internal/library/log"
	"emptyProStruct/internal/util/transaction"
	"time"

	"github.com/urfave/cli"
	"go.uber.org/zap"
)

type OrderServiceScript interface {
	CancelOrder(ctx *cli.Context) error
}

type OrderServiceScriptImpl struct {
	orderRepository interfaces.OrderInterface
	txManager       transaction.Transaction
}

// NewOrderServiceScript 创建一个新的 OrderServiceScript 实例。
//
// orderRepository 是一个实现了 interfaces.OrderInterface 接口的订单存储库。
// txManager 是一个实现了 transaction.Transaction 接口的事务管理器。
//
// 返回值是一个实现了 OrderServiceScript 接口的 OrderServiceScript 实例。
func NewOrderServiceScript(orderRepository interfaces.OrderInterface,
	txManager transaction.Transaction) OrderServiceScript {
	return &OrderServiceScriptImpl{
		orderRepository: orderRepository,
		txManager:       txManager,
	}
}

// CancelOrder 取消订单
//
// 参数：
//
//	ctx *cli.Context: 命令行接口上下文
//
// 返回值：
//
//	error: 错误信息，如果成功返回nil
func (o *OrderServiceScriptImpl) CancelOrder(ctx *cli.Context) error {
	newCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	orderCond := &fields.OrderCond{
		Status: fields.OrderStatusInit,
	}
	orders, err := o.orderRepository.GetListByCond(newCtx, orderCond)
	if err != nil {
		return err
	}
	log.Debug("cancel order list", zap.Any("orders", orders))
	for _, order := range orders {
		expireTime := order.CreatedAt.Add(time.Duration(order.ExpireTime))
		if time.Now().Before(expireTime) {
			continue
		}
		order.Status = fields.OrderStatusCanceled
		err := o.orderRepository.Update(newCtx, nil, &order, map[string]any{"id": order.ID})
		if err != nil {
			return err
		}
	}
	return nil
}
