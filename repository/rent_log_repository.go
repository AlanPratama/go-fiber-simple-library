package repository

import (
	"context"
	"errors"
	"go-fiber-library-app/model"
	requestutil "go-fiber-library-app/pkg/request-util"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type RentLogRepositoryInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.RentLogModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.RentLogModel, error)
	Create(ctx context.Context, rentLog *model.RentLogModel) error
	Update(ctx context.Context, rentLog *model.RentLogModel) error
	Delete(ctx context.Context, id uint) error
}

type rentLogRepository struct {
	db *gorm.DB
}

func NewRentLogRepository(db *gorm.DB) RentLogRepositoryInterface {
	return &rentLogRepository{
		db: db,
	}
}
func (u *rentLogRepository) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.RentLogModel, int64, error) {
	requestutil.CheckPaginationRequest(&page, &limit, &sortBy, &sortOrder)
	sortBy = "rent_logs." + sortBy

	query := u.db.WithContext(ctx).
		Model(&model.RentLogModel{})

	if search != "" {
		search = "%" + search + "%"

		query = query.
			Joins("JOIN users u ON u.id = rent_logs.user_id").
			Joins("JOIN books b ON b.id = rent_logs.book_id").
			Where(`
				(
					u.name ILIKE ? OR
					u.email ILIKE ? OR
					b.title ILIKE ? OR
					b.description ILIKE ?
				)
			`, search, search, search, search)
	}

	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[rentLogRepository] GetAll - 2: %v", err)
		return nil, 0, err
	}

	offset := (page - 1) * limit
	rentLogs := []model.RentLogModel{}
	if err := query.
		Preload("User").
		Preload("Book").
		Limit(limit).
		Offset(offset).
		Order(sortBy + " " + sortOrder).
		Find(&rentLogs).Error; err != nil {
		log.Errorf("[rentLogRepository] GetAll - 2: %v", err)
		return nil, 0, err
	}

	return rentLogs, totalRecords, nil
}

func (u *rentLogRepository) GetByID(ctx context.Context, id uint) (*model.RentLogModel, error) {
	rentLog := model.RentLogModel{}
	err := u.db.WithContext(ctx).
		Preload("User").
		Preload("Book").
		Find(&rentLog, id).Error

	if err != nil {
		log.Errorf("[rentLogRepository] GetByID - 1: %v", err)
		return nil, err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) || rentLog.ID == 0 {
		log.Errorf("[rentLogRepository] GetByID - 2: %v", err)
		return nil, errors.New("Log pinjaman tidak ditemukan")
	}

	return &rentLog, nil
}

func (u *rentLogRepository) Create(ctx context.Context, rentLog *model.RentLogModel) error {
	if err := u.db.WithContext(ctx).Preload("User").Preload("Book").Create(&rentLog).Error; err != nil {
		log.Errorf("[rentLogRepository] Create - 1: %v", err)
		return err
	}

	return nil
}

func (u *rentLogRepository) Update(ctx context.Context, rentLog *model.RentLogModel) error {
	if err := u.db.WithContext(ctx).Save(&rentLog).Error; err != nil {
		log.Errorf("[rentLogRepository] Update - 1: %v", err)
		return err
	}

	return nil
}

func (u *rentLogRepository) Delete(ctx context.Context, id uint) error {
	rentLog, err := u.GetByID(ctx, id)

	if err != nil {
		log.Errorf("[rentLogRepository] Delete - 1: %v", err)
		return err
	}

	if err = u.db.WithContext(ctx).Delete(&rentLog).Error; err != nil {
		log.Errorf("[rentLogRepository] Delete - 2: %v", err)
		return err
	}

	return nil
}
