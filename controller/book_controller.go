package controller

import (
	"go-fiber-library-app/controller/request"
	"go-fiber-library-app/model"
	"go-fiber-library-app/pkg/mapper"
	requestutil "go-fiber-library-app/pkg/request-util"
	responseutil "go-fiber-library-app/pkg/response-util"
	validator "go-fiber-library-app/pkg/validation"
	"go-fiber-library-app/usecase"

	"github.com/gofiber/fiber/v2"
)

type BookControllerInterface interface {
	GetAll(ctx *fiber.Ctx) error
	GetByID(ctx *fiber.Ctx) error
	Create(ctx *fiber.Ctx) error
	Update(ctx *fiber.Ctx) error
	Delete(ctx *fiber.Ctx) error
}

type bookController struct {
	bookUsecase usecase.BookUsecaseInterface
}

func NewBookController(bookUsecase usecase.BookUsecaseInterface) BookControllerInterface {
	return &bookController{
		bookUsecase: bookUsecase,
	}
}

func (b *bookController) GetAll(ctx *fiber.Ctx) error {
	var request request.PaginationRequest
	if err := ctx.QueryParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid request", nil)
	}

	page := request.Page
	limit := request.Limit
	search := request.Search
	sortBy := request.SortBy
	sortOrder := request.SortOrder

	requestutil.CheckPaginationRequest(&page, &limit, &sortBy, &sortOrder)

	books, total, err := b.bookUsecase.GetAll(ctx.Context(), page, limit, search, sortBy, sortOrder)

	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, "Terjadi kesalahan pada sistem", nil)
	}

	rootPagination := mapper.ResponseRootPagination(mapper.BookListToDTO(books), page, limit, int(total))

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Books fetched successfully", rootPagination)
}

func (b *bookController) GetByID(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	book, err := b.bookUsecase.GetByID(ctx.Context(), id)

	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	bookDTO := mapper.BookToDTO(*book)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Book fetched successfully", bookDTO)
}

func (b *bookController) Create(ctx *fiber.Ctx) error {
	var request request.BookRequest

	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadGateway, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	reqModel := model.BookModel{
		Title:       request.Title,
		Description: request.Description,
		Stock:       int(request.Stock),
	}

	categoryIDs := request.CategoryIDs

	if err := b.bookUsecase.Create(ctx.Context(), &reqModel, categoryIDs); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	bookDTO := mapper.BookToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Book created successfully", bookDTO)
}

func (b *bookController) Update(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	var request request.BookRequest

	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadGateway, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	reqModel := model.BookModel{
		ID:          id,
		Title:       request.Title,
		Description: request.Description,
		Stock:       int(request.Stock),
	}

	categoryIDs := request.CategoryIDs

	if err := b.bookUsecase.Update(ctx.Context(), &reqModel, categoryIDs); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	bookDTO := mapper.BookToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Book updated successfully", bookDTO)
}

func (b *bookController) Delete(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")
	if err != nil {
		return err
	}

	if err := b.bookUsecase.Delete(ctx.Context(), id); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Book deleted successfully", nil)
}
