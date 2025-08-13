package transaction

import "gorm.io/gorm"

type Transaction interface {
	Execute(txFunc func(tx Transaction) error) error
	SubTransaction(txFunc func(tx Transaction) error) error
	Commit() error
	Rollback() error
	DB() *gorm.DB
}
