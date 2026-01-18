package repository

import (
	"context"
	"errors"
	"go-fiber-library-app/model"
	requestutil "go-fiber-library-app/pkg/request-util"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.UserModel, int64, error)
	GetByID(ctx context.Context, id uint) (*model.UserModel, error)
	Create(ctx context.Context, user *model.UserModel) error
	Update(ctx context.Context, user *model.UserModel) error
	Delete(ctx context.Context, id uint) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &userRepository{
		db: db,
	}
}

func (u *userRepository) GetAll(ctx context.Context, page, limit int, search, sortBy, sortOrder string) ([]model.UserModel, int64, error) {
	requestutil.CheckPaginationRequest(&page, &limit, &sortBy, &sortOrder)

	query := u.db.WithContext(ctx).Model(&model.UserModel{})

	if search != "" {
		search = "%" + search + "%"
		query = query.Where("name ILIKE ? email ILIKE ?", search, search)
	}

	var totalRecords int64
	if err := query.Count(&totalRecords).Error; err != nil {
		log.Errorf("[userRepository] GetAll - 2: %v", err)
		return nil, 0, err
	}

	offset := (page - 1) * limit
	users := []model.UserModel{}
	if err := query.Preload("RentLogs").
		Limit(limit).
		Offset(offset).
		Order(sortBy + " " + sortOrder).
		Find(&users).Error; err != nil {
		log.Errorf("[userRepository] GetAll - 2: %v", err)
		return nil, 0, err
	}

	return users, totalRecords, nil
}

func (u *userRepository) GetByID(ctx context.Context, id uint) (*model.UserModel, error) {
	user := model.UserModel{}
	err := u.db.WithContext(ctx).Preload("RentLogs").Find(&user, id).Error

	if err != nil {
		log.Errorf("[userRepository] GetByID - 1: %v", err)
		return nil, err
	}

	if errors.Is(err, gorm.ErrRecordNotFound) || user.ID == 0 {
		log.Errorf("[userRepository] GetByID - 2: %v", err)
		return nil, errors.New("User tidak ditemukan")
	}

	return &user, nil
}

func (u *userRepository) Create(ctx context.Context, user *model.UserModel) error {
	if err := u.db.WithContext(ctx).Create(&user).Error; err != nil {
		log.Errorf("[userRepository] Create - 1: %v", err)
		return err
	}

	return nil
}

func (u *userRepository) Update(ctx context.Context, user *model.UserModel) error {
	if err := u.db.WithContext(ctx).Save(&user).Error; err != nil {
		log.Errorf("[userRepository] Update - 1: %v", err)
		return err
	}

	return nil
}

func (u *userRepository) Delete(ctx context.Context, id uint) error {
	user, err := u.GetByID(ctx, id)

	if err != nil {
		log.Errorf("[userRepository] Delete - 1: %v", err)
		return err
	}

	if err = u.db.WithContext(ctx).Delete(&user).Error; err != nil {
		log.Errorf("[userRepository] Delete - 2: %v", err)
		return err
	}

	return nil
}
