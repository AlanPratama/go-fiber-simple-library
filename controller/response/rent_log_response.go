package response

import (
	"go-fiber-library-app/model/enum"
	"time"
)

type RentLogDTO struct {
	ID        uint            `json:"id" gorm:"primaryKey;autoIncrement"`
	Status    enum.RentStatus `json:"status"`
	UserID    uint            `json:"user_id"`
	BookID    uint            `json:"book_id"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`

	User UserDTO `json:"user"`
	Book BookDTO `json:"book"`
}
