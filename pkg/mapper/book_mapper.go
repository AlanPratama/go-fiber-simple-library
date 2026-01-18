package mapper

import (
	"go-fiber-library-app/controller/response"
	"go-fiber-library-app/model"
)

func BookToDTO(bookModel model.BookModel) response.BookDTO {
	return response.BookDTO{
		ID:          bookModel.ID,
		Title:       bookModel.Title,
		Description: bookModel.Description,
		Stock:       bookModel.Stock,
		CreatedAt:   bookModel.CreatedAt,
		UpdatedAt:   bookModel.UpdatedAt,
		Categories:  CategoryListToDTO(bookModel.Categories),
		RentLogs:    RentLogListToDTO(bookModel.RentLogs),
	}
}

func BookListToDTO(bookModels []model.BookModel) []response.BookDTO {
	bookDTOs := []response.BookDTO{}

	for _, bookModel := range bookModels {
		bookDTOs = append(bookDTOs, BookToDTO(bookModel))
	}

	return bookDTOs
}

func BookToModel(bookDTO response.BookDTO) model.BookModel {
	return model.BookModel{
		ID:          bookDTO.ID,
		Title:       bookDTO.Title,
		Description: bookDTO.Description,
		Stock:       bookDTO.Stock,
		CreatedAt:   bookDTO.CreatedAt,
		UpdatedAt:   bookDTO.UpdatedAt,
	}
}
