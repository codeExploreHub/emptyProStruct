package fields

const (
	// 正常
	UserStatusNormal = 1
	// 冻结
	UserStatusFrozen = 2
)

type UserCond struct {
	UserID int64
	Status int
	Name   string
}
