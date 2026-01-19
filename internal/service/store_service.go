package service

import (
	"context"
	"time"

	"github.com/abu-umair/resto-microservice/internal/entity"
	"github.com/abu-umair/resto-microservice/internal/repository"
	"github.com/abu-umair/resto-microservice/internal/utils"
	"github.com/abu-umair/resto-microservice/pb/auth"
	"github.com/abu-umair/resto-microservice/pb/store"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type IStoreService interface {
	CreateStore(ctx context.Context, request *store.CreateStoreRequest) (*store.CreateStoreResponse, error)
}

type storeService struct {
	storeRepository repository.IStoreRepository
}

func (ss *storeService) CreateStore(ctx context.Context, request *store.CreateStoreRequest) (*store.CreateStoreResponse, error) {
	//? apakah password sama dengan confirm password
	if request.Password != request.PasswordConfirmation {
		return &auth.RegisterResponse{
			Base: utils.BadRequestResponse("Password is not matched"),
		}, nil
	}

	//? ngecek email ke DB
	//* layer repository, utk akses DB (clean arsitektur)
	user, err := as.authRepository.GetUserByEmail(ctx, request.Email)
	if err != nil {
		return nil, err
	}

	//* jika emal sudah terdaftar/ada, di error in
	if user != nil {
		return &auth.RegisterResponse{
			Base: utils.BadRequestResponse("User already exist"),
		}, nil
	}

	//? Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), 10)
	if err != nil {
		return nil, err
	}

	//? Insert ke DB
	newUser := entity.Users{
		Id:        uuid.NewString(),
		FullName:  request.FullName,
		Email:     request.Email,
		Password:  string(hashedPassword),
		RoleCode:  entity.UserRoleUser,
		CreatedAt: time.Now(),
		CreatedBy: &request.FullName,
	}

	err = as.authRepository.InsertUser(ctx, &newUser)
	if err != nil {
		return nil, err
	}

	return &store.CreateStoreResponse{
		Base: utils.SuccessResponse("User is registered"),
	}, nil
}

func NewStoreService(storeRepository repository.IStoreRepository) IStoreService {
	return &storeService{
		storeRepository: storeRepository,
	}
}
