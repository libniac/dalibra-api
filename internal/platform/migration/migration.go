package migration

import (
	"fmt"

	authrepository "dalibra-api/internal/modules/auth/repository"
	clothingrepository "dalibra-api/internal/modules/clothing/repository"

	"gorm.io/gorm"
)

// Run applies the database schema for every registered application module.
func Run(db *gorm.DB) error {
	migrations := []struct {
		name string
		run  func(*gorm.DB) error
	}{
		{name: "auth", run: authrepository.AutoMigrate},
		{name: "clothing", run: clothingrepository.AutoMigrate},
	}

	for _, migration := range migrations {
		if err := migration.run(db); err != nil {
			return fmt.Errorf("migrate %s module: %w", migration.name, err)
		}
	}

	return nil
}
