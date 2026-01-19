package repository

import (
	"context"
	"database/sql"

	"github.com/abu-umair/resto-microservice/internal/entity"
)

type IStoreRepository interface {
	CreateNewStore(ctx context.Context, store *entity.Store) error
}

type storeRepository struct {
	db *sql.DB //?Menyimpan koneksi database
}

func (sr *storeRepository) CreateNewStore(ctx context.Context, store *entity.Store) error {
	_, err := sr.db.ExecContext(
		ctx,
		`INSERT INTO stores (id, name, image_file_name, address, created_at, created_by, updated_at, updated_by, deleted_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,

		store.Id,
		store.Name,
		store.ImageFileName,
		store.Address,
		store.CreatedAt,
		store.CreatedBy,
		store.UpdatedAt,
		store.UpdatedBy,
		store.DeletedBy,
	)

	if err != nil {
		return err
	}

	return nil
}

func NewStoreRepository(db *sql.DB) IStoreRepository {
	return &storeRepository{db: db}
}
