package entities

import "time"

type Product struct {
	ID        string    `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string    `gorm:"column:name;not null;unique"`
	Price     float64   `gorm:"column:price;not null"`
	Status    string    `gorm:"column:status;not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}
