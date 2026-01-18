package model

import "time"

type BookModel struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Categories []CategoryModel `gorm:"many2many:book_category;"`
	RentLogs   []RentLogModel  `json:"rent_logs" gorm:"foreignKey:BookID"`
}

type BookModelTabler interface {
	TableName() string
}

func (BookModel) TableName() string {
	return "books"
}
