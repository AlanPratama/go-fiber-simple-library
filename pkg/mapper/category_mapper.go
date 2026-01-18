package mapper

import (
	"go-fiber-library-app/controller/response"
	"go-fiber-library-app/model"
)

func CategoryToDTO(categoryModel model.CategoryModel) response.CategoryDTO {
	return response.CategoryDTO{
		ID:        categoryModel.ID,
		Name:      categoryModel.Name,
		CreatedAt: categoryModel.CreatedAt,
		UpdatedAt: categoryModel.UpdatedAt,
		Books:     BookListToDTO(categoryModel.Books),
	}
}

func CategoryListToDTO(categoryModels []model.CategoryModel) []response.CategoryDTO {
	categoryDTOs := []response.CategoryDTO{}

	for _, category := range categoryModels {
		categoryDTOs = append(categoryDTOs, CategoryToDTO(category))
	}

	return categoryDTOs
}

func CategoryToModel(categoryDTO response.CategoryDTO) model.CategoryModel {
	return model.CategoryModel{
		ID:        categoryDTO.ID,
		Name:      categoryDTO.Name,
		CreatedAt: categoryDTO.CreatedAt,
		UpdatedAt: categoryDTO.UpdatedAt,
	}
}
