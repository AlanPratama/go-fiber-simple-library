package usecase

import (
	"context"
	"go-fiber-library-app/model"
	"go-fiber-library-app/repository"
)

type UserUsecaseInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.UserModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.UserModel, error)
	Create(ctx context.Context, user *model.UserModel) error
	Update(ctx context.Context, user *model.UserModel) error
	Delete(ctx context.Context, id uint) error
}

type userUsecase struct {
	userRepo repository.UserRepositoryInterface
}

func NewUserUsecase(userRepo repository.UserRepositoryInterface) UserUsecaseInterface {
	return &userUsecase{
		userRepo: userRepo,
	}
}

func (u *userUsecase) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.UserModel, int64, error) {
	return u.userRepo.GetAll(ctx, page, limit, search, sortBy, sortOrder)
}

func (u *userUsecase) GetByID(ctx context.Context, id uint) (*model.UserModel, error) {
	return u.userRepo.GetByID(ctx, id)
}

func (u *userUsecase) Create(ctx context.Context, user *model.UserModel) error {
	return u.userRepo.Create(ctx, user)
}

func (u *userUsecase) Update(ctx context.Context, user *model.UserModel) error {
	return u.userRepo.Update(ctx, user)
}

func (u *userUsecase) Delete(ctx context.Context, id uint) error {
	return u.userRepo.Delete(ctx, id)
}
