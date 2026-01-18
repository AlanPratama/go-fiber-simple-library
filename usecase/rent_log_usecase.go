package usecase

import (
	"context"
	"go-fiber-library-app/model"
	"go-fiber-library-app/repository"
)

type RentLogUsecaseInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.RentLogModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.RentLogModel, error)
	Create(ctx context.Context, rentLog *model.RentLogModel) error
	Update(ctx context.Context, rentLog *model.RentLogModel) error
	Delete(ctx context.Context, id uint) error
}

type rentLogUsecase struct {
	rentLogRepo repository.RentLogRepositoryInterface
}

func NewRentLogUsecase(rentLogRepo repository.RentLogRepositoryInterface) RentLogUsecaseInterface {
	return &rentLogUsecase{
		rentLogRepo: rentLogRepo,
	}
}

func (c *rentLogUsecase) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.RentLogModel, int64, error) {
	return c.rentLogRepo.GetAll(ctx, page, limit, search, sortBy, sortOrder)
}

func (c *rentLogUsecase) GetByID(ctx context.Context, id uint) (*model.RentLogModel, error) {
	return c.rentLogRepo.GetByID(ctx, id)
}

func (c *rentLogUsecase) Create(ctx context.Context, rentLog *model.RentLogModel) error {
	return c.rentLogRepo.Create(ctx, rentLog)
}

func (c *rentLogUsecase) Update(ctx context.Context, rentLog *model.RentLogModel) error {
	return c.rentLogRepo.Update(ctx, rentLog)
}

func (c *rentLogUsecase) Delete(ctx context.Context, id uint) error {
	return c.rentLogRepo.Delete(ctx, id)
}
