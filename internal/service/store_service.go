package service

import (
	"context"

	"github.com/abu-umair/resto-microservice/internal/entity"
	jwtentity "github.com/abu-umair/resto-microservice/internal/entity/jwt"
	"github.com/abu-umair/resto-microservice/internal/repository"
	"github.com/abu-umair/resto-microservice/internal/utils"
	"github.com/abu-umair/resto-microservice/pb/store"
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
