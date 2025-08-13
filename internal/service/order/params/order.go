package params

type OrderBuyRequest struct {
	ProductID int `form:"product_id" binding:"required"`
	UserID    int `form:"user_id" binding:"required"`
}

type CancelRequest struct {
	OrderID string `form:"order_id" binding:"required"`
	UserID  int    `form:"user_id" binding:"required"`
}

type GetOrderListRequest struct {
	UserID      int    `form:"user_id" binding:"required"`
	OrderID     string `form:"order_id"`
	ProductID   int    `form:"product_id"`
	Status      int    `form:"status"`
	SCreateTime string `form:"create_start_time"`
	ECreateTime string `form:"create_end_time"`
	SUpdateTime string `form:"update_start_time"`
	EUpdateTime string `form:"update_end_time"`
	Page        int    `form:"page"`
	Size        int    `form:"size"`
}

type GetOrderDetailRequest struct {
	OrderID string `form:"order_id" binding:"required"`
	UserID  int    `form:"user_id" binding:"required"`
}

type CreateOrderRequest struct {
	ProductID int     `form:"product_id" binding:"required"`
	UserID    int64   `form:"user_id" binding:"required"`
	Price     float64 `form:"price" binding:"required"`
	OrderID   string  `form:"order_id" binding:"required"`
	Status    int     `form:"status" binding:"required"`
}
