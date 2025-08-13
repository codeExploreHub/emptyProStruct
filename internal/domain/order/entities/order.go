package entities

import "time"

type Order struct {
	ID         int       `gorm:"column:id;primaryKey;autoIncrement"`
	UserID     int64     `gorm:"column:user_id;not null;unique"`
	ProductID  int       `gorm:"column:product_id;not null;unique"`
	Price      float64   `gorm:"column:price;not null"`
	Status     int       `gorm:"column:status;not null"`
	OrderID    string    `gorm:"column:order_id;not null;unique"`
	ExpireTime int64     `gorm:"column:expire_time;not null"`
	CreatedAt  time.Time `gorm:"column:create_time;not null"`
	UpdatedAt  time.Time `gorm:"column:update_time;not null"`
}

// NewOrder 创建一个新的Order实例
//
// 返回值:
//
//	*Order: 一个新的Order实例指针
func NewOrder() *Order {
	return &Order{}
}

func (o *Order) SetUserID(userID int64) *Order {
	o.UserID = userID
	return o
}

func (o *Order) SetID(id int) *Order {
	o.ID = id
	return o
}

func (o *Order) SetProductID(productID int) *Order {
	o.ProductID = productID
	return o
}

func (o *Order) SetPrice(price float64) *Order {
	o.Price = price
	return o
}

func (o *Order) SetStatus(status int) *Order {
	o.Status = status
	return o
}

func (o *Order) SetOrderID(orderID string) *Order {
	o.OrderID = orderID
	return o
}

func (o *Order) SetCreatedAt(createdAt time.Time) *Order {
	o.CreatedAt = createdAt
	return o
}

func (o *Order) SetUpdatedAt(updatedAt time.Time) *Order {
	o.UpdatedAt = updatedAt
	return o
}

func (o *Order) SetExpireTime(expireTime int64) *Order {
	o.ExpireTime = expireTime
	return o
}
