package model

import (
	"go-fiber-library-app/model/enum"
	"time"
)

type RentLogModel struct {
	ID        uint            `json:"id" gorm:"primaryKey;autoIncrement"`
	Status    enum.RentStatus `json:"status" gorm:"type:varchar(20);not null;default:'BORROWED'"`
	UserID    uint            `json:"user_id"`
	BookID    uint            `json:"book_id"`
	User      UserModel       `json:"user" gorm:"foreignKey:UserID"`
	Book      BookModel       `json:"book" gorm:"foreignKey:BookID"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type RentLogModelTabler interface {
	TableName() string
}

func (RentLogModel) TableName() string {
	return "rent_logs"
}
