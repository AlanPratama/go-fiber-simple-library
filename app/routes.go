package app

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, container *Container) {
	api := app.Group("/api")

	category := api.Group("/category")
	category.Get("/", container.CategoryController.GetAll)
	category.Get("/:id", container.CategoryController.GetByID)
	category.Post("/", container.CategoryController.Create)
	category.Put("/:id", container.CategoryController.Update)
	category.Delete("/:id", container.CategoryController.Delete)

	book := api.Group("/book")
	book.Get("/", container.BookController.GetAll)
	book.Get("/:id", container.BookController.GetByID)
	book.Post("/", container.BookController.Create)
	book.Put("/:id", container.BookController.Update)
	book.Delete("/:id", container.BookController.Delete)

	user := api.Group("/user")
	user.Get("/", container.UserController.GetAll)
	user.Get("/:id", container.UserController.GetByID)
	user.Post("/", container.UserController.Create)
	user.Put("/:id", container.UserController.Update)
	user.Delete("/:id", container.UserController.Delete)

	rentLog := api.Group("/rent-log")
	rentLog.Get("/", container.RentLogController.GetAll)
	rentLog.Get("/:id", container.RentLogController.GetByID)
	rentLog.Post("/", container.RentLogController.Create)
	rentLog.Put("/:id", container.RentLogController.Update)
	rentLog.Delete("/:id", container.RentLogController.Delete)
}
