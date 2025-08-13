package dto

type OrderDetailDTO struct {
	UserID    int     `json:"user_id"`
	ProductID int     `json:"product_id"`
	Price     float64 `json:"price"`
	Status    int     `json:"status"`
	OrderID   string  `json:"order_id"`
	CreatedAt string  `json:"create_time"`
	UpdatedAt string  `json:"update_time"`
}

type OrderListDTO struct {
	OrderList []OrderDetailDTO `json:"list"`
	Total     int              `json:"total"`
}
