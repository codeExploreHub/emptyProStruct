package user

import (
	"context"
	"emptyProStruct/internal/domain/user/entities"
	"emptyProStruct/internal/domain/user/fields"
	"emptyProStruct/internal/domain/user/interfaces"
	"emptyProStruct/internal/repository"

	"gorm.io/gorm"
)

type UserQueryFunc func(db *gorm.DB)

type userRepositoryImpl struct {
	repo *repository.Repository
}

func NewUserRepositoryImpl(repo *repository.Repository) interfaces.UserInterface {
	return &userRepositoryImpl{repo: repo}
}

func (u *userRepositoryImpl) TableName() string {
	return "user"
}

func (u *userRepositoryImpl) GetUserByCond(ctx context.Context, userCond *fields.UserCond) ([]entities.User, error) {
	var users []entities.User
	db := u.repo.DB().WithContext(ctx).Table(u.TableName())
	u.buildQueryCond(db, userCond)
	err := db.Order("id desc").Scan(&users).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return users, nil
}

func (u *userRepositoryImpl) queryUserID(userID int64) UserQueryFunc {
	return func(db *gorm.DB) {
		if userID != 0 {
			db = db.Where("user_id = ?", userID)
		}
	}
}

func (u *userRepositoryImpl) queryName(name string) UserQueryFunc {
	return func(db *gorm.DB) {
		if name != "" {
			db = db.Where("name = ?", name)
		}
	}
}

func (u *userRepositoryImpl) queryStatus(status int) UserQueryFunc {
	return func(db *gorm.DB) {
		if status != 0 {
			db = db.Where("status = ?", status)
		}
	}
}

func (u *userRepositoryImpl) buildQueryCond(db *gorm.DB, userCond *fields.UserCond) {
	funcs := []UserQueryFunc{
		u.queryUserID(userCond.UserID),
		u.queryName(userCond.Name),
		u.queryStatus(userCond.Status),
	}
	// 依次将查询条件作用到 db
	for _, f := range funcs {
		f(db)
	}
}
