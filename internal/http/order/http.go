package order

import (
	"emptyProStruct/internal/http/order/controllers"
	"emptyProStruct/internal/middlewares"

	"github.com/gin-gonic/gin"
)

type HTTPRouter struct {
	orderController *controllers.OrderController
}

func NewHTTPRouter(orderController *controllers.OrderController) *HTTPRouter {
	return &HTTPRouter{
		orderController: orderController,
	}
}

func (httpRouter *HTTPRouter) RegisterRoutes(r *gin.Engine) {
	orderGroup := r.Group("/order")
	orderGroup.Use(
		middlewares.Auth,
	)
	orderGroup.GET("/list", httpRouter.orderController.GetOrderList)
	orderGroup.POST("/add", httpRouter.orderController.CreateOrder)
}
