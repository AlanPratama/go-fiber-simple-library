package usecase

import (
	"context"
	"go-fiber-library-app/model"
	"go-fiber-library-app/repository"
)

type CategoryUsecaseInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.CategoryModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.CategoryModel, error)
	Create(ctx context.Context, category *model.CategoryModel) error
	Update(ctx context.Context, category *model.CategoryModel) error
	Delete(ctx context.Context, id uint) error
}

type categoryUsecase struct {
	categoryRepo repository.CategoryRepositoryInterface
}

func NewCategoryUsecase(categoryRepo repository.CategoryRepositoryInterface) CategoryUsecaseInterface {
	return &categoryUsecase{
		categoryRepo: categoryRepo,
	}
}

func (c *categoryUsecase) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.CategoryModel, int64, error) {
	return c.categoryRepo.GetAll(ctx, page, limit, search, sortBy, sortOrder)
}

func (c *categoryUsecase) GetByID(ctx context.Context, id uint) (*model.CategoryModel, error) {
	return c.categoryRepo.GetByID(ctx, id)
}

func (c *categoryUsecase) Create(ctx context.Context, category *model.CategoryModel) error {
	return c.categoryRepo.Create(ctx, category)
}

func (c *categoryUsecase) Update(ctx context.Context, category *model.CategoryModel) error {
	return c.categoryRepo.Update(ctx, category)
}

func (c *categoryUsecase) Delete(ctx context.Context, id uint) error {
	return c.categoryRepo.Delete(ctx, id)
}
