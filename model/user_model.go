package model

import "time"

type UserModel struct {
	ID        uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	RentLogs []RentLogModel `json:"rent_logs" gorm:"foreignKey:UserID"`
}

type UserModelTabler interface {
	TableName() string
}

func (UserModel) TableName() string {
	return "users"
}
