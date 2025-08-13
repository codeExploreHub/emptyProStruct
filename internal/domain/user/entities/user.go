package entities

import "time"

type User struct {
	ID        int       `gorm:"type:int;column:id;primaryKey;autoIncrement"`
	UserID    int64     `gorm:"type:bigint;column:user_id;not null;unique"`
	Password  string    `gorm:"type:varchar(255);column:password;not null"`
	Name      string    `gorm:"type:varchar(255);column:name;not null;unique"`
	Age       int       `gorm:"type:int;column:age;not null"`
	Status    int       `gorm:"type:int;column:status;not null"`
	CreatedAt time.Time `gorm:"type:datetime;column:create_time;not null"`
	UpdatedAt time.Time `gorm:"type:datetime;column:update_time;not null"`
}
