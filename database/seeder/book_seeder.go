package seeder

import (
	"fmt"
	"go-fiber-library-app/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

func SeedBook(db *gorm.DB) {
	books := []model.BookModel{
		{Title: "Buku - Comedy", Description: "Asa", Stock: 10},
		{Title: "Buku - Horror", Description: "Asa", Stock: 10},
		{Title: "Buku - Slice of Life", Description: "Asa", Stock: 10},
	}

	for _, book := range books {
		if err := db.FirstOrCreate(&book, &model.BookModel{Title: book.Title, Description: book.Description, Stock: book.Stock}).Error; err != nil {
			log.Errorf("[SeedBook] - FAILED: %v", err)
			return
		}

		log.Infof("[SeedBook] - SUCCESS: %v", books)
	}
}

func SeedBookWithCategories(db *gorm.DB, total int) {
	log.Info("Seeding books with categories...")

	categories := []model.CategoryModel{
		{Name: "Comedy"},
		{Name: "Horror"},
		{Name: "Slice of Life"},
		{Name: "Drama"},
		{Name: "Action"},
	}

	for i := range categories {
		db.FirstOrCreate(&categories[i], model.CategoryModel{Name: categories[i].Name})
	}

	for i := 1; i <= total; i++ {
		book := model.BookModel{
			Title:       fmt.Sprintf("Book #%d", i),
			Description: "Seeder generated book",
			Stock:       10 + (i % 5),
		}

		if err := db.Create(&book).Error; err != nil {
			log.Errorf("Failed create book %d: %v", i, err)
			continue
		}

		assignedCategories := []model.CategoryModel{
			categories[i%len(categories)],
		}

		if err := db.Model(&book).
			Association("Categories").
			Append(&assignedCategories); err != nil {

			log.Errorf("Failed attach category book %d: %v", i, err)
			continue
		}

		if i%1000 == 0 {
			log.Infof("Seeded %d books", i)
		}
	}

	log.Infof("Seeder finished: %d books", total)
}
