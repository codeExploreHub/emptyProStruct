package repository

import (
	"emptyProStruct/internal/repository/mysql"
	"emptyProStruct/internal/util/transaction"
	"fmt"

	"gorm.io/gorm"
)

type GormTransaction struct {
	db *gorm.DB
	tx *gorm.DB
}

// NewGromTransaction 创建一个新的 GormTransaction 实例
//
// 参数:
//
//	db: *mysql.BasicDB 类型，指向一个 mysql.BasicDB 实例的指针
//
// 返回值:
//
//	*GormTransaction 类型，返回一个指向新创建的 GormTransaction 实例的指针
func NewGromTransaction(db *mysql.BasicDB) *GormTransaction {
	return &GormTransaction{db: db.DB, tx: nil}
}

// 将事务执行包装为一个函数，避免每次调用.Begin()和Commit()方法，txFunc是用户传入的事务函数
// 在执行这个函数之前，开启事务，执行过程如果没有出错，就提交事务，如果出错了，就回滚
func (g *GormTransaction) Execute(txFunc func(tx transaction.Transaction) error) (err error) {
	tx := g.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			rollbackErr := tx.Rollback().Error
			if rollbackErr != nil {
				err = rollbackErr
			} else {
				err = fmt.Errorf("transaction panic: %v", r)
			}
		}
	}()
	// 执行用户自定义的事务函数
	err = txFunc(&GormTransaction{db: g.db, tx: tx})
	if err != nil {
		rollbackErr := tx.Rollback().Error
		if rollbackErr != nil {
			return rollbackErr
		}
		return err
	}
	// 提交事务
	return tx.Commit().Error
}

// SubTransaction 方法用于执行一个子事务。
// 参数 txFunc 是一个函数，该函数接受一个 transaction.Transaction 类型的参数，并返回一个 error 类型的值。
// 如果子事务执行成功，则返回 nil；否则返回相应的错误信息。
//
// 该方法首先开启一个新的子事务 subTx。
// 如果开启子事务失败，则返回相应的错误信息。
//
// 然后，定义一个延迟执行的匿名函数，用于捕获并处理可能出现的 panic。
// 如果发生 panic，则尝试回滚子事务，并返回相应的错误信息。
//
// 接着，调用用户自定义的事务函数 txFunc，传入一个封装了当前数据库连接和子事务的 GormTransaction 实例。
// 如果 txFunc 执行成功，则提交子事务并返回提交结果；否则回滚子事务并返回相应的错误信息。
func (g *GormTransaction) SubTransaction(txFunc func(tx transaction.Transaction) error) (err error) {
	subTx := g.tx.Begin()
	if subTx.Error != nil {
		return subTx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			rollbackErr := subTx.Rollback().Error
			if rollbackErr != nil {
				err = rollbackErr
			} else {
				err = fmt.Errorf("transaction panic: %v", r)
			}
		}
	}()
	// 执行用户自定义的事务函数
	err = txFunc(&GormTransaction{db: g.db, tx: subTx})
	if err != nil {
		rollbackErr := subTx.Rollback().Error
		if rollbackErr != nil {
			return rollbackErr
		}
		return err
	}
	// 提交事务
	return subTx.Commit().Error
}

func (g *GormTransaction) DB() *gorm.DB {
	if g.tx != nil {
		return g.tx
	}
	return g.db
}

func (g *GormTransaction) Rollback() error {
	if g.tx != nil {
		return g.tx.Rollback().Error
	}
	return nil
}

func (g *GormTransaction) Commit() error {
	if g.tx != nil {
		return g.tx.Commit().Error
	}
	return nil
}
