package service

import (
	"context"
	"time"

	"github.com/abu-umair/resto-microservice/internal/entity"
	jwtentity "github.com/abu-umair/resto-microservice/internal/entity/jwt"
	"github.com/abu-umair/resto-microservice/internal/repository"
	"github.com/abu-umair/resto-microservice/internal/utils"
	"github.com/abu-umair/resto-microservice/pb/store"
	"github.com/google/uuid"
)

type IStoreService interface {
	CreateStore(ctx context.Context, request *store.CreateStoreRequest) (*store.CreateStoreResponse, error)
}

type storeService struct {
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

	// *apakah image ada

	// *insert ke DB
	storeEntity := entity.Store{
		Id:            uuid.NewString(),
		Name:          request.Name,
		Address:       request.Address,
		ImageFileName: request.ImageFileName,
		CreatedAt:     time.Now(),
		CreatedBy:     claims.FullName,
	}

	err = ss.storeRepository.CreateNewStore(ctx, &storeEntity)
	if err != nil {
		return nil, err
	}

	// *success
	return &store.CreateStoreResponse{
		Base: utils.SuccessResponse("Store successfully created"),
	}, nil
}

func NewStoreService(storeRepository repository.IStoreRepository) IStoreService {
	return &storeService{
		storeRepository: storeRepository,
	}
}
