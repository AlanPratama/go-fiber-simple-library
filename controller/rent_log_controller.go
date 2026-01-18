package controller

import (
	"go-fiber-library-app/controller/request"
	"go-fiber-library-app/model"
	"go-fiber-library-app/model/enum"
	"go-fiber-library-app/pkg/mapper"
	requestutil "go-fiber-library-app/pkg/request-util"
	responseutil "go-fiber-library-app/pkg/response-util"
	validator "go-fiber-library-app/pkg/validation"
	"go-fiber-library-app/usecase"

	"github.com/gofiber/fiber/v2"
)

type RentLogControllerInterface interface {
	GetAll(ctx *fiber.Ctx) error
	GetByID(ctx *fiber.Ctx) error
	Create(ctx *fiber.Ctx) error
	Update(ctx *fiber.Ctx) error
	Delete(ctx *fiber.Ctx) error
}

type rentLogController struct {
	rentLogUsecase usecase.RentLogUsecaseInterface
}

func NewRentLogController(rentLogUsecase usecase.RentLogUsecaseInterface) RentLogControllerInterface {
	return &rentLogController{
		rentLogUsecase: rentLogUsecase,
	}
}

func (c *rentLogController) GetAll(ctx *fiber.Ctx) error {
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

	modelRentLogs, total, err := c.rentLogUsecase.GetAll(ctx.Context(), page, limit, search, sortBy, sortOrder)

	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, "Terjadi kesalahan pada sistem", nil)
	}

	rootPagination := mapper.ResponseRootPagination(mapper.RentLogListToDTO(modelRentLogs), page, limit, int(total))

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "RentLogs fetched successfully", rootPagination)
}

func (c *rentLogController) GetByID(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	rentLogModel, err := c.rentLogUsecase.GetByID(ctx.Context(), id)
	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	rentLogDTO := mapper.RentLogToDTO(*rentLogModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "RentLog fetched successfully", rentLogDTO)
}

func (c *rentLogController) Create(ctx *fiber.Ctx) error {
	var request request.RentLogRequest
	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	if !request.IsValidStatus() {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Status tidak valid", nil)
	}

	reqModel := model.RentLogModel{
		Status: enum.RentStatus(request.Status),
		UserID: request.UserID,
		BookID: request.BookID,
	}

	if err := c.rentLogUsecase.Create(ctx.Context(), &reqModel); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	rentLogDTO := mapper.RentLogToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "RentLog created successfully", rentLogDTO)
}

func (c *rentLogController) Update(ctx *fiber.Ctx) error {
	var request request.RentLogRequest
	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	if !request.IsValidStatus() {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Status tidak valid", nil)
	}

	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	reqModel := model.RentLogModel{
		ID:     id,
		Status: enum.RentStatus(request.Status),
		UserID: request.UserID,
		BookID: request.BookID,
	}

	if err := c.rentLogUsecase.Update(ctx.Context(), &reqModel); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	rentLogDTO := mapper.RentLogToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "RentLog updated successfully", rentLogDTO)
}

func (c *rentLogController) Delete(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	if err := c.rentLogUsecase.Delete(ctx.Context(), id); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "RentLog deleted successfully", nil)
}
