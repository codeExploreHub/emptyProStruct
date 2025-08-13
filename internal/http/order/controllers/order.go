package controllers

import (
	"emptyProStruct/internal/library/response"
	"emptyProStruct/internal/service/order/params"
	"emptyProStruct/internal/service/order/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderController struct {
	orderService service.OrderService
}

func NewOrderController(orderService service.OrderService) *OrderController {
	return &OrderController{
		orderService: orderService,
	}
}

func (o *OrderController) GetOrderList(ctx *gin.Context) {
	var orderListReq params.GetOrderListRequest
	// 自动根据Content-Type绑定
	if err := ctx.ShouldBind(&orderListReq); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	orderList, err := o.orderService.GetListByCond(ctx, orderListReq)
	if err != nil {
		response.Error(ctx, 0, err.Error())
		return
	}
	response.Success(ctx, orderList)
}

func (o *OrderController) CreateOrder(ctx *gin.Context) {
	var createOrderReq params.CreateOrderRequest
	// 自动根据Content-Type绑定
	if err := ctx.ShouldBind(&createOrderReq); err != nil {
		response.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}

	err := o.orderService.CreateOrder(ctx, createOrderReq)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(ctx, "创建订单成功")
}
