package request

import "go-fiber-library-app/model/enum"

type RentLogRequest struct {
	Status string `json:"status" validate:"required"`
	UserID uint   `json:"user_id" validate:"required"`
	BookID uint   `json:"book_id" validate:"required"`
}

func (r RentLogRequest) IsValidStatus() bool {
	status := enum.RentStatus(r.Status)

	switch status {
	case enum.RentStatusBorrowed,
		enum.RentStatusReturned,
		enum.RentStatusLate:
		return true
	default:
		return false
	}
}
