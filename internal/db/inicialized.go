package db

import "CrediGest/internal/app"

func Init() error {

	if err := DB.AutoMigrate(app.Models...); err != nil {
		return err
	}

	var count int64
	err := DB.Model(&app.Role{}).Count(&count).Error
	if err != nil {
		return err
	}

	if count == 0 {
		if err := DB.CreateInBatches(&Roles, len(Roles)).Error; err != nil {
			return err
		}
	}

	return nil
}
