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

type UserControllerInterface interface {
	GetAll(ctx *fiber.Ctx) error
	GetByID(ctx *fiber.Ctx) error
	Create(ctx *fiber.Ctx) error
	Update(ctx *fiber.Ctx) error
	Delete(ctx *fiber.Ctx) error
}

type userController struct {
	userUsecase usecase.UserUsecaseInterface
}

func NewUserController(userUsecase usecase.UserUsecaseInterface) UserControllerInterface {
	return &userController{
		userUsecase: userUsecase,
	}
}

func (u *userController) GetAll(ctx *fiber.Ctx) error {
	var request request.PaginationRequest

	if err := ctx.QueryParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadGateway, "Invalid request", nil)
	}

	page := request.Page
	limit := request.Limit
	search := request.Search
	sortBy := request.SortBy
	sortOrder := request.SortOrder

	requestutil.CheckPaginationRequest(&page, &limit, &sortBy, &sortOrder)

	userModels, total, err := u.userUsecase.GetAll(ctx.Context(), page, limit, search, sortBy, sortOrder)

	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, "Terjadi kesalahan pada sistem", nil)
	}

	rootPagination := mapper.ResponseRootPagination(mapper.UserListToDTO(userModels), page, limit, int(total))

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "Users fetched successfully", rootPagination)
}

func (u *userController) GetByID(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	userModel, err := u.userUsecase.GetByID(ctx.Context(), id)

	if err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusInternalServerError, err.Error(), nil)
	}

	userDTO := mapper.UserToDTO(*userModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "User fetched successfully", userDTO)
}

func (u *userController) Create(ctx *fiber.Ctx) error {
	var request request.UserRequest

	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	reqModel := model.UserModel{
		Name:  request.Name,
		Email: request.Email,
	}

	if err := u.userUsecase.Create(ctx.Context(), &reqModel); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	userDTO := mapper.UserToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "User created successfully", userDTO)
}

func (u *userController) Update(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	var request request.UserRequest

	if err := ctx.BodyParser(&request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, "Invalid request", nil)
	}

	if err := validator.Validate(request); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	reqModel := model.UserModel{
		ID:    id,
		Name:  request.Name,
		Email: request.Email,
	}

	if err := u.userUsecase.Update(ctx.Context(), &reqModel); err != nil {
		return responseutil.BuildResponse(ctx, fiber.StatusBadRequest, err.Error(), nil)
	}

	userDTO := mapper.UserToDTO(reqModel)

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "User updated successfully", userDTO)
}

func (u *userController) Delete(ctx *fiber.Ctx) error {
	id, err := requestutil.GetParamUint(ctx, "id", "ID is required")

	if err != nil {
		return err
	}

	if err := u.userUsecase.Delete(ctx.Context(), id); err != nil {
		return err
	}

	return responseutil.BuildResponse(ctx, fiber.StatusOK, "User deleted successfully", nil)
}
