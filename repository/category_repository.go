package repository

import (
	"context"
	"errors"
	"go-fiber-library-app/model"
	requestutil "go-fiber-library-app/pkg/request-util"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type CategoryRepositoryInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.CategoryModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.CategoryModel, error)
	Create(ctx context.Context, category *model.CategoryModel) error
	Update(ctx context.Context, category *model.CategoryModel) error
	Delete(ctx context.Context, id uint) error
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepositoryInterface {
	return &categoryRepository{
		db: db,
	}
}

func (c *categoryRepository) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.CategoryModel, int64, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[categoryRepository] GetAll - 1: %v", ctx.Err())
		return nil, 0, ctx.Err()
	default:
	}

	requestutil.CheckPaginationRequest(&page, &limit, &sortBy, &sortOrder)

	offset := (page - 1) * limit

	query := c.db.WithContext(ctx).Model(&model.CategoryModel{})

	if search != "" {
		query = query.Where("name ILIKE ?", "%"+search+"%")
	}

	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[categoryRepository] GetAll - 2: %v", err)
		return nil, 0, err
	}

	categories := []model.CategoryModel{}
	if err := query.
		Preload("Books").
		Limit(limit).
		Offset(offset).
		Order(sortBy + " " + sortOrder).
		Find(&categories).Error; err != nil {
		log.Errorf("[categoryRepository] GetAll - 3: %v", err)
		return nil, 0, err
	}

	return categories, totalRecords, nil
}

func (c *categoryRepository) GetByID(ctx context.Context, id uint) (*model.CategoryModel, error) {
	select {
	case <-ctx.Done():
		log.Errorf("[categoryRepository] GetByID - 1: %v", ctx.Err())
		return nil, ctx.Err()
	default:
	}

	category := model.CategoryModel{}
	err := c.db.WithContext(ctx).
		Preload("Books").
		Find(&category, id).Error

	if err != nil {
		log.Errorf("[categoryRepository] GetByID - 2: %v", err)
		return nil, ctx.Err()
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("kategori tidak ditemukan")
	}

	if category.ID == 0 {
		log.Errorf("[categoryRepository] GetByID - 3: %v", "Kategori tidak ditemukan")
		return nil, errors.New("Kategori tidak ditemukan")
	}

	return &category, nil
}

func (c *categoryRepository) Create(ctx context.Context, category *model.CategoryModel) error {
	select {
	case <-ctx.Done():
		log.Errorf("[categoryRepository] Create - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	if err := c.db.WithContext(ctx).Create(&category).Error; err != nil {
		log.Errorf("[categoryRepository] Create - 2: %v", err)
		return err
	}

	return nil
}

func (c *categoryRepository) Update(ctx context.Context, category *model.CategoryModel) error {
	select {
	case <-ctx.Done():
		log.Errorf("[categoryRepository] Update - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	if err := c.db.WithContext(ctx).Save(&category).Error; err != nil {
		log.Errorf("[categoryRepository] Update - 2: %v", err)
		return err
	}

	return nil
}

func (c *categoryRepository) Delete(ctx context.Context, id uint) error {
	select {
	case <-ctx.Done():
		log.Errorf("[categoryRepository] Update - 1: %v", ctx.Err())
		return ctx.Err()
	default:
	}

	category := model.CategoryModel{}
	if err := c.db.WithContext(ctx).Preload("Books").Where("id = ?", id).Find(&category).Error; err != nil {
		log.Errorf("[categoryRepository] Update - 2: %v", err)
		return err
	}

	if len(category.Books) > 0 {
		return errors.New("Kategori masih dipakai di buku lain")
	}

	if err := c.db.WithContext(ctx).Delete(&category).Error; err != nil {
		log.Errorf("[categoryRepository] Update - 3: %v", err)
		return err
	}

	return nil
}
