package app

import (
	"go-fiber-library-app/config"
	"go-fiber-library-app/controller"
	"go-fiber-library-app/database"
	"go-fiber-library-app/repository"
	"go-fiber-library-app/usecase"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	CategoryController controller.CategoryControllerInterface
	BookController     controller.BookControllerInterface
	UserController     controller.UserControllerInterface
	RentLogController  controller.RentLogControllerInterface
}

func BuildContainer() *Container {
	config := config.NewConfig()

	db, err := database.ConnectionPostgres(*config)

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	categoryRepo := repository.NewCategoryRepository(db.DB)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)
	categoryController := controller.NewCategoryController(categoryUsecase)

	bookRepo := repository.NewBookRepository(db.DB)
	bookUsecase := usecase.NewBookUsecase(bookRepo)
	bookController := controller.NewBookController(bookUsecase)

	userRepo := repository.NewUserRepository(db.DB)
	userUsecase := usecase.NewUserUsecase(userRepo)
	userController := controller.NewUserController(userUsecase)

	rentLogRepo := repository.NewRentLogRepository(db.DB)
	rentLogUsecase := usecase.NewRentLogUsecase(rentLogRepo)
	rentLogController := controller.NewRentLogController(rentLogUsecase)

	return &Container{
		CategoryController: categoryController,
		BookController:     bookController,
		UserController:     userController,
		RentLogController:  rentLogController,
	}
}
