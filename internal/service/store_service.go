package service

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/abu-umair/resto-microservice/internal/entity"
	jwtentity "github.com/abu-umair/resto-microservice/internal/entity/jwt"
	"github.com/abu-umair/resto-microservice/internal/repository"
	"github.com/abu-umair/resto-microservice/internal/utils"
	"github.com/abu-umair/resto-microservice/pb/store"
)

type IStoreService interface {
	CreateStore(ctx context.Context, request *store.CreateStoreRequest) (*store.CreateStoreResponse, error)
	DetailStore(ctx context.Context, request *store.DetailStoreRequest) (*store.DetailStoreResponse, error)
}

type storeService struct {
	db              *sql.DB
	storeRepository repository.IStoreRepository
}

func (ss *storeService) CreateStore(ctx context.Context, request *store.CreateStoreRequest) (*store.CreateStoreResponse, error) {
	//* Get data token
	claims, err := jwtentity.GetClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	//* apakah role user adl Owner
	if claims.Role != entity.UserRoleOwner {
		return nil, utils.UnauthenticatedResponse()
	}

	tx, err := ss.db.Begin()
	if err != nil {
		return nil, err
	}

	defer func() {
		if e := recover(); e != nil {
			if tx != nil {
				tx.Rollback() //?rollback jika ada error saan runtime
			}

			debug.PrintStack() //?agar ada stock tracenya yang digunakan utk debug
			panic(e)           //?agar bisa nyampai ke Middleware
		}
	}()

	defer func() {
		if err != nil && tx != nil {
			tx.Rollback() //?rollback jika ada error
		}
	}()

	storeRepo := ss.storeRepository.WithTransaction(tx)

	// *insert ke DB
	storeEntity := entity.Store{
		Id:            request.Id,
		Name:          request.Name,
		Address:       request.Address,
		ImageFileName: request.ImageFileName,
		CreatedAt:     time.Now(),
		CreatedBy:     claims.FullName,
	}

	err = storeRepo.CreateNewStore(ctx, &storeEntity)
	if err != nil {
		return nil, err
	}

	// *apakah image ada
	imagePath := filepath.Join("storage", storeEntity.Id, "store", request.ImageFileName)
	_, err = os.Stat(imagePath)
	if err != nil {
		if os.IsNotExist(err) {
			return &store.CreateStoreResponse{
				Base: utils.BadRequestResponse("File not found"),
			}, nil
		}
		return nil, err
	}

	err = tx.Commit() //?harus dicommit agar data tersimpan
	if err != nil {
		return nil, err
	}

	// *success
	return &store.CreateStoreResponse{
		Base: utils.SuccessResponse("Store successfully created"),
	}, nil
}

func (ss *storeService) DetailStore(ctx context.Context, request *store.DetailStoreRequest) (*store.DetailStoreResponse, error) {

	//* Get data token
	claims, err := jwtentity.GetClaimsFromContext(ctx)
	if err != nil {
		return nil, err
	}

	//* apakah role user adl Owner
	if claims.Role != entity.UserRoleOwner {
		return nil, utils.UnauthenticatedResponse()
	}

	// * Get store by store_id
	storeEntity, err := ss.storeRepository.GetStoreById(ctx, request.Id)
	if err != nil {
		return nil, err
	}

	//* Apabila null store_id, return not found
	if storeEntity == nil {
		return &store.DetailStoreResponse{
			Base: utils.NotFoundResponse("Store not found"),
		}, nil
	}

	// *success
	return &store.DetailStoreResponse{
		Base:          utils.SuccessResponse("Store Detail Success"),
		Id:            storeEntity.Id,
		Name:          storeEntity.Name,
		Address:       storeEntity.Address,
		ImageFileName: fmt.Sprintf("%s/store/%s", os.Getenv("STORAGE_SERVICE_URL"), storeEntity.ImageFileName),
	}, nil
}

func NewStoreService(db *sql.DB, storeRepository repository.IStoreRepository) IStoreService {
	return &storeService{
		db:              db,
		storeRepository: storeRepository,
	}
}
