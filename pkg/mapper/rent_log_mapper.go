package mapper

import (
	"go-fiber-library-app/controller/response"
	"go-fiber-library-app/model"
)

func RentLogToDTO(rentLogModel model.RentLogModel) response.RentLogDTO {
	return response.RentLogDTO{
		ID:        rentLogModel.ID,
		Status:    rentLogModel.Status,
		UserID:    rentLogModel.UserID,
		BookID:    rentLogModel.BookID,
		CreatedAt: rentLogModel.CreatedAt,
		UpdatedAt: rentLogModel.UpdatedAt,
		User:      UserToDTO(rentLogModel.User),
		Book:      BookToDTO(rentLogModel.Book),
	}
}

func RentLogListToDTO(rentLogModels []model.RentLogModel) []response.RentLogDTO {
	rentLogs := []response.RentLogDTO{}

	for _, rentLog := range rentLogModels {
		rentLogs = append(rentLogs, RentLogToDTO(rentLog))
	}

	return rentLogs
}
