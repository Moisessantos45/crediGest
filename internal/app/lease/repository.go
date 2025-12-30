package lease

import (
	"CrediGest/internal/app"

	"gorm.io/gorm"
)

type LeaseRepository struct {
	DB *gorm.DB
}

func (r *LeaseRepository) GetAllLeases() ([]app.Lease, error) {

	var leases []app.Lease

	if err := r.DB.Find(&leases).Error; err != nil {
		return nil, err
	}

	return leases, nil
}

func (r *LeaseRepository) GetLeaseByID(id uint) (app.Lease, error) {

	var lease app.Lease

	if err := r.DB.First(&lease, id).Error; err != nil {
		return app.Lease{}, err
	}

	return lease, nil
}

func (r *LeaseRepository) GetLeasesByAccountNumber(num string) ([]app.Lease, error) {

	var leases []app.Lease

	if err := r.DB.First(&leases, "account_number = ?", num).Error; err != nil {
		return nil, err
	}

	return leases, nil
}

func (r *LeaseRepository) GetByIdUser(id uint) ([]app.Lease, error) {

	var leases []app.Lease

	if err := r.DB.Model(&app.Lease{}).Where("user_id=?", id).Find(&leases).Error; err != nil {
		return nil, err
	}

	return leases, nil
}

func (r *LeaseRepository) CreateLease(lease app.Lease) (app.Lease, error) {

	if err := r.DB.Create(&lease).Error; err != nil {
		return app.Lease{}, err
	}

	return lease, nil
}

func (r *LeaseRepository) CreateLeaseTx(lease app.Lease, tx *gorm.DB) (app.Lease, error) {

	if err := tx.Create(&lease).Error; err != nil {
		return app.Lease{}, err
	}

	return lease, nil
}

func (r *LeaseRepository) UpdateLease(id uint, lease app.Lease) (app.Lease, error) {

	var existingLease app.Lease

	if err := r.DB.First(&existingLease, id).Error; err != nil {
		return app.Lease{}, err
	}

	if err := r.DB.Save(&lease).Error; err != nil {
		return app.Lease{}, err
	}

	return lease, nil
}

func (r *LeaseRepository) UpdateLeaseTx(tx *gorm.DB, id uint, lease app.Lease) (app.Lease, error) {

	var existingLease app.Lease

	if err := tx.First(&existingLease, id).Error; err != nil {
		return app.Lease{}, err
	}

	if err := tx.Save(&lease).Error; err != nil {
		return app.Lease{}, err
	}

	return lease, nil
}
