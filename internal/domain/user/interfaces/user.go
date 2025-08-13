package interfaces

import (
	"context"
	"emptyProStruct/internal/domain/user/entities"
	"emptyProStruct/internal/domain/user/fields"
)

type UserInterface interface {
	GetUserByCond(ctx context.Context, userCond *fields.UserCond) ([]entities.User, error)
}
