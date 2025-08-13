package service

import (
	"context"
	"emptyProStruct/internal/domain/order/entities"
	"emptyProStruct/internal/domain/order/fields"
	"emptyProStruct/internal/domain/order/interfaces"
	"emptyProStruct/internal/library/log"
	"emptyProStruct/internal/service/order/dto"
	"emptyProStruct/internal/service/order/params"
	"emptyProStruct/internal/util/parse"
	"emptyProStruct/internal/util/transaction"

	"go.uber.org/zap"
)

type OrderService interface {
	GetListByCond(ctx context.Context, req params.GetOrderListRequest) (*dto.OrderListDTO, error)
	CreateOrder(ctx context.Context, createOrderReq params.CreateOrderRequest) error
}

type OrderServiceImpl struct {
	orderRepository interfaces.OrderInterface
	txManager       transaction.Transaction
}

// NewOrderService 函数用于创建一个新的 OrderService 实例
//
// 参数：
//   - orderRepository: 实现了 interfaces.OrderInterface 接口的订单存储库
//   - txManager: 一个实现了 transaction.Transaction 接口的事务管理器
//
// 返回值：
//   - OrderService: 一个实现了 OrderService 接口的订单服务实例
func NewOrderService(orderRepository interfaces.OrderInterface,
	txManager transaction.Transaction) OrderService {
	return &OrderServiceImpl{
		orderRepository: orderRepository,
		txManager:       txManager,
	}
}

// GetListByCond 根据条件获取订单列表
// ctx: 上下文
// req: 获取订单列表的请求参数
// 返回: OrderListDTO 类型的订单列表DTO对象，error 错误信息
func (o *OrderServiceImpl) GetListByCond(ctx context.Context, req params.GetOrderListRequest) (*dto.OrderListDTO, error) {

	var orderCond = o.buildQueryCond(req)
	var orderListDTO = &dto.OrderListDTO{}
	orders, err := o.orderRepository.GetListByCond(ctx, orderCond)
	if err != nil {
		return nil, err
	}
	orderListDTO.Total = len(orders)
	for _, order := range orders {
		orderListDTO.OrderList = append(orderListDTO.OrderList, dto.OrderDetailDTO{
			UserID:    int(order.UserID),
			ProductID: order.ProductID,
			Price:     order.Price,
			Status:    order.Status,
			OrderID:   order.OrderID,
			CreatedAt: parse.FormatTime(order.CreatedAt),
			UpdatedAt: parse.FormatTime(order.UpdatedAt),
		})
	}
	log.Debug("GetListByCond success", zap.Any("orderListDTO", orderListDTO))
	return orderListDTO, nil
}

// buildQueryCond 根据请求参数构建查询条件
//
// 参数:
//
//	req: GetOrderListRequest 请求参数
//
// 返回值:
//
//	*fields.OrderCond: 查询条件对象指针
func (o *OrderServiceImpl) buildQueryCond(req params.GetOrderListRequest) *fields.OrderCond {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 {
		req.Size = 1
	}
	var orderCond fields.OrderCond
	if req.OrderID != "" {
		orderCond.OrderIDs = []string{req.OrderID}
	}
	if req.ProductID != 0 {
		orderCond.ProductIDs = []int{req.ProductID}
	}
	if req.UserID != 0 {
		orderCond.UserID = req.UserID
	}
	if req.Status != 0 {
		orderCond.Status = req.Status
	}
	if req.SCreateTime != "" {
		orderCond.CreateTime = []string{req.SCreateTime, req.ECreateTime}
	}
	if req.SUpdateTime != "" {
		orderCond.UpdateTime = []string{req.SUpdateTime, req.EUpdateTime}
	}
	orderCond.Pagination = fields.Pagination{Page: req.Page, Size: req.Size}
	return &orderCond
}

// CreateOrder 创建订单
// ctx: 上下文对象，用于传递请求范围内的值、取消信号、截止日期等
// createOrderReq: 创建订单请求参数
// 返回值: 如果成功，返回nil；如果失败，返回错误信息
func (o *OrderServiceImpl) CreateOrder(ctx context.Context, createOrderReq params.CreateOrderRequest) error {
	var orders []*entities.Order
	order := entities.NewOrder().
		SetStatus(createOrderReq.Status).
		SetOrderID(createOrderReq.OrderID).
		SetPrice(createOrderReq.Price).
		SetProductID(createOrderReq.ProductID).
		SetUserID(createOrderReq.UserID)
	orders = append(orders, order)
	err := o.txManager.Execute(func(tx transaction.Transaction) error {
		err := o.orderRepository.Add(ctx, tx, orders)
		return err
	})
	return err
}
