package mapper

import (
	"go-fiber-library-app/controller/response"
	"go-fiber-library-app/model"
)

func UserToDTO(userModel model.UserModel) response.UserDTO {
	return response.UserDTO{
		ID:        userModel.ID,
		Name:      userModel.Name,
		Email:     userModel.Email,
		CreatedAt: userModel.CreatedAt,
		UpdatedAt: userModel.UpdatedAt,

		RentLogs: RentLogListToDTO(userModel.RentLogs),
	}
}

func UserListToDTO(userModels []model.UserModel) []response.UserDTO {
	userDTOs := []response.UserDTO{}

	for _, userModel := range userModels {
		userDTOs = append(userDTOs, UserToDTO(userModel))
	}

	return userDTOs
}
