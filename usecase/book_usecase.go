package usecase

import (
	"context"
	"go-fiber-library-app/model"
	"go-fiber-library-app/repository"
)

type BookUsecaseInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.BookModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.BookModel, error)
	Create(ctx context.Context, book *model.BookModel, categoryIDs []int64) error
	Update(ctx context.Context, book *model.BookModel, categoryIDs []int64) error
	Delete(ctx context.Context, id uint) error
}

type bookUsecase struct {
	bookRepo repository.BookRepositoryInterface
}

func NewBookUsecase(bookRepo repository.BookRepositoryInterface) BookUsecaseInterface {
	return &bookUsecase{
		bookRepo: bookRepo,
	}
}

func (b *bookUsecase) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.BookModel, int64, error) {
	return b.bookRepo.GetAll(ctx, page, limit, search, sortBy, sortOrder)
}

func (b *bookUsecase) GetByID(ctx context.Context, id uint) (*model.BookModel, error) {
	return b.bookRepo.GetByID(ctx, id)
}

func (b *bookUsecase) Create(ctx context.Context, book *model.BookModel, categoryIDs []int64) error {
	return b.bookRepo.Create(ctx, book, categoryIDs)
}

func (b *bookUsecase) Update(ctx context.Context, book *model.BookModel, categoryIDs []int64) error {
	return b.bookRepo.Update(ctx, book, categoryIDs)
}

func (b *bookUsecase) Delete(ctx context.Context, id uint) error {
	return b.bookRepo.Delete(ctx, id)
}
