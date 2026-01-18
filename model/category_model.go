package model

import "time"

type CategoryModel struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Books []BookModel `gorm:"many2many:book_category;"`
}

type CategoryModelTabler interface {
	TableName() string
}

func (CategoryModel) TableName() string {
	return "categories"
}
