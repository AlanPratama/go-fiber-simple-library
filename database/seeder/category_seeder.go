package seeder

import (
	"go-fiber-library-app/model"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

func SeedCategory(db *gorm.DB) {
	categories := []model.CategoryModel{
		{Name: "Comedy"},
		{Name: "Horror"},
		{Name: "Slice of Life"},
	}

	for _, category := range categories {
		if err := db.FirstOrCreate(&category, &model.CategoryModel{Name: category.Name}).Error; err != nil {
			log.Errorf("[SeedCategory] - FAILED: %v", err)
			return
		}

		log.Infof("[SeedCategory] - SUCCESS: %v", category)
	}
}
