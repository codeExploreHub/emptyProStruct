package fields

const (
	AProductID            = 10000
	OrderStatusInit       = 1 // 未付款
	OrderStatusSuccess    = 2 // 付款成功
	OrderStatusFailed     = 3 // 付款失败
	OrderStatusProcessing = 4 // 处理中
	OrderStatusCanceled   = 5 // 取消
)

type (
	OrderCond struct {
		OrderIDs   []string
		ProductIDs []int
		CreateTime []string
		UpdateTime []string
		UserID     int
		Status     int
		Pagination
	}

	Pagination struct {
		Page int
		Size int
	}
)
