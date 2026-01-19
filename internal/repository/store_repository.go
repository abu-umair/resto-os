package repository

import (
	"database/sql"
)

type IStoreRepository interface {
}

type storeRepository struct {
	db *sql.DB //?Menyimpan koneksi database
}

func NewStoreRepository(db *sql.DB) IStoreRepository {
	return &storeRepository{db: db}
}
