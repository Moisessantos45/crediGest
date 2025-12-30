package credit

import (
	"CrediGest/internal/app"

	"gorm.io/gorm"
)

type CreditRepository struct {
	DB *gorm.DB
}

func (r *CreditRepository) BeginTransaction() (*gorm.DB, error) {
	tx := r.DB.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	return tx, nil
}

func (r *CreditRepository) GetAllCredits() ([]app.Credit, error) {
	var credits []app.Credit

	if err := r.DB.Find(&credits).Error; err != nil {
		return nil, err
	}

	return credits, nil
}

func (r *CreditRepository) GetCreditByID(id uint) (app.Credit, error) {
	var credit app.Credit

	if err := r.DB.Preload("User").First(&credit, id).Error; err != nil {
		return app.Credit{}, err
	}

	return credit, nil
}

func (r *CreditRepository) GetCreditsByUserID(userID uint) ([]app.Credit, error) {
	var credits []app.Credit

	if err := r.DB.Where("user_id = ?", userID).Find(&credits).Error; err != nil {
		return nil, err
	}

	return credits, nil
}

func (r *CreditRepository) CreateCredit(credit app.Credit) (app.Credit, error) {

	if err := r.DB.Create(&credit).Error; err != nil {
		return app.Credit{}, err
	}

	return credit, nil
}

func (r *CreditRepository) UpdateCredit(id uint, credit app.Credit) (app.Credit, error) {

	if err := r.DB.Save(&credit).Error; err != nil {
		return app.Credit{}, err
	}

	return credit, nil
}

func (r *CreditRepository) UpdateCreditTx(tx *gorm.DB, id uint, credit app.Credit) (app.Credit, error) {

	var existingCredit app.Credit
	if err := tx.First(&existingCredit, id).Error; err != nil {
		return app.Credit{}, err
	}

	if err := tx.Save(&credit).Error; err != nil {
		return app.Credit{}, err
	}

	return credit, nil
}
