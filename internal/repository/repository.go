package repository

import (
	"emptyProStruct/internal/repository/mysql"
	"emptyProStruct/internal/repository/redis"
)

type Repository struct {
	db      *mysql.BasicDB
	redisDB *redis.Redis
}

func NewRepository(db *mysql.BasicDB, redisDB *redis.Redis) *Repository {
	return &Repository{
		db:      db,
		redisDB: redisDB,
	}
}

func (r *Repository) DB() *mysql.BasicDB {
	return r.db
}

func (r *Repository) Redis() *redis.Redis {
	return r.redisDB
}
