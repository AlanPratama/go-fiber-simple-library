package repository

import (
	"context"
	"errors"
	"go-fiber-library-app/model"
	requestutil "go-fiber-library-app/pkg/request-util"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type BookRepositoryInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.BookModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.BookModel, error)
	Create(ctx context.Context, book *model.BookModel, categoryIDs []int64) error
	Update(ctx context.Context, book *model.BookModel, categoryIDs []int64) error
	Delete(ctx context.Context, id uint) error
}

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) BookRepositoryInterface {
	return &bookRepository{
		db: db,
	}
}

func (b *bookRepository) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.BookModel, int64, error) {
	requestutil.CheckPaginationRequest(&page, &limit, &sortBy, &sortOrder)

	offset := (page - 1) * limit

	query := b.db.WithContext(ctx).Model(&model.BookModel{})

	if search != "" {
		query = query.Where("title ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[bookRepository] GetAll - 1: %v", err)
		return nil, 0, err
	}

	books := []model.BookModel{}
	if err := b.db.
		Preload("Categories").
		Preload("RentLogs").
		Limit(limit).
		Offset(offset).
		Order(sortBy + " " + sortOrder).
		Find(&books).Error; err != nil {
		log.Errorf("[bookRepository] GetAll - 2: %v", err.Error())
		return nil, 0, err
	}

	return books, totalRecords, nil
}

func (b *bookRepository) GetByID(ctx context.Context, id uint) (*model.BookModel, error) {
	book := model.BookModel{}
	err := b.db.WithContext(ctx).
		Preload("Categories").
		Preload("RentLogs").
		Where("id = ?", id).
		Find(&book).Error

	if err != nil {
		log.Errorf("[bookRepository] GetAll - 1: %v", err)
		return nil, err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) || book.ID == 0 {
		log.Errorf("[bookRepository] GetByID - 2: %v", "Buku tidak ditemukan")
		return nil, errors.New("Buku tidak ditemukan")
	}

	return &book, nil
}

func (b *bookRepository) Create(ctx context.Context, book *model.BookModel, categoryIDs []int64) error {

	if err := b.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&book).Error; err != nil {
			return err
		}

		if len(categoryIDs) > 0 {
			categoriesModel := []model.CategoryModel{}

			if err := tx.Where("id IN ?", categoryIDs).Find(&categoriesModel).Error; err != nil {
				return err
			}

			if len(categoriesModel) != len(categoryIDs) {
				return errors.New("one or more categories not found")
			}

			if err := tx.Model(book).Association("Categories").Append(&categoriesModel); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		log.Errorf("[bookRepository] Create - 1: %v", err)
		return err
	}

	return nil
}

func (b *bookRepository) Update(ctx context.Context, book *model.BookModel, categoryIDs []int64) error {

	if err := b.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		var existing model.BookModel
		if err := tx.First(&existing, book.ID).Error; err != nil {
			return err
		}

		if err := tx.Model(&existing).Updates(map[string]interface{}{
			"title":       book.Title,
			"description": book.Description,
			"stock":       book.Stock,
		}).Error; err != nil {
			return err
		}

		var categories []model.CategoryModel
		if categoryIDs != nil {

			if len(categoryIDs) > 0 {
				if err := tx.
					Where("id IN ?", categoryIDs).
					Find(&categories).Error; err != nil {
					return err
				}

				if len(categories) != len(categoryIDs) {
					return errors.New("one or more categories not found")
				}
			}

			if err := tx.
				Model(&existing).
				Association("Categories").
				Replace(&categories); err != nil {
				return err
			}
		}

		*book = existing

		return nil
	}); err != nil {
		log.Errorf("[bookRepository] Update - 1: %v", err)
		return err
	}

	return nil
}

func (b *bookRepository) Delete(ctx context.Context, id uint) error {
	book, err := b.GetByID(ctx, id)
	if err != nil {
		log.Errorf("[bookRepository] Delete - 1: %v", err)
		return err
	}

	if len(book.Categories) > 0 {
		return errors.New("Buku masih dipakai di kategori lain")
	}

	if err := b.db.WithContext(ctx).Delete(&book).Error; err != nil {
		log.Errorf("[bookRepository] Delete - 2: %v", err)
		return err
	}

	return nil
}
