package db

import (
	"fmt"

	"github.com/Stackdome/Axernel-Strands/internal/db/migrations"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func Migrate(database *gorm.DB) error {
	if len(migrations.MigrationList) == 0 {
		return nil
	}

	options := *gormigrate.DefaultOptions
	options.UseTransaction = true

	migrator := gormigrate.New(database, &options, migrations.MigrationList)
	if err := migrator.Migrate(); err != nil {
		return fmt.Errorf("run database migrations: %w", err)
	}
	return nil
}
