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

type CategoryControllerInterface interface {
	GetAll(ctx *fiber.Ctx) error
	GetByID(ctx *fiber.Ctx) error
	Create(ctx *fiber.Ctx) error
	Update(ctx *fiber.Ctx) error
	Delete(ctx *fiber.Ctx) error
}

type categoryController struct {
	categoryUsecase usecase.CategoryUsecaseInterface
}

func NewCategoryController(categoryUsecase usecase.CategoryUsecaseInterface) CategoryControllerInterface {
	return &categoryController{
		categoryUsecase: categoryUsecase,
	}
}

func (c *categoryController) GetAll(ctx *fiber.Ctx) error {
	var request request.PaginationRequest

	if err := ctx.QueryParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid Request", nil)
	}

	page := request.Page
	limit := request.Limit
	search := request.Search
	sortBy := request.SortBy
	sortOrder := request.SortOrder

	requestutil.CheckPaginationRequest(&page, &limit, &sortBy, &sortOrder)

	modelCategories, total, err := c.categoryUsecase.GetAll(ctx.Context(), page, limit, search, sortBy, sortOrder)

	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, "Terjadi kesalahan pada sistem", nil)
	}

	rootPagination := mapper.ResponseRootPagination(mapper.CategoryListToDTO(modelCategories), page, limit, int(total))

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Categories fetched successfully", rootPagination)
}

func (c *categoryController) GetByID(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	categoryModel, err := c.categoryUsecase.GetByID(ctx.Context(), id)
	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	categoryDTO := mapper.CategoryToDTO(*categoryModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Category fetched successfully", categoryDTO)
}

func (c *categoryController) Create(ctx *fiber.Ctx) error {
	var request request.CategoryRequest
	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	reqModel := model.CategoryModel{
		Name: request.Name,
	}

	if err := c.categoryUsecase.Create(ctx.Context(), &reqModel); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	categoryDTO := mapper.CategoryToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Category created successfully", categoryDTO)
}

func (c *categoryController) Update(ctx *fiber.Ctx) error {
	var request request.CategoryRequest
	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	reqModel := model.CategoryModel{
		ID:   id,
		Name: request.Name,
	}

	if err := c.categoryUsecase.Update(ctx.Context(), &reqModel); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	categoryDTO := mapper.CategoryToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Category updated successfully", categoryDTO)
}

func (c *categoryController) Delete(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	if err := c.categoryUsecase.Delete(ctx.Context(), id); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Category deleted successfully", nil)
}
