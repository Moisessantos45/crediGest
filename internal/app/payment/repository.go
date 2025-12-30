package payment

import (
	"CrediGest/internal/app"
	"errors"

	"gorm.io/gorm"
)

type PaymentRepository struct {
	DB *gorm.DB
}

func (r *PaymentRepository) GetAllPayments() ([]app.Payment, error) {
	var payments []app.Payment

	if err := r.DB.Find(&payments).Error; err != nil {
		return nil, err
	}

	return payments, nil
}

func (r *PaymentRepository) GetPaymentsByLeaseID(lease uint) ([]app.Payment, error) {
	var payments []app.Payment

	if err := r.DB.Where("lease_id = ?", lease).Find(&payments).Error; err != nil {
		return nil, err
	}

	return payments, nil
}

func (r *PaymentRepository) GetPaymentByID(id uint) (app.Payment, error) {
	var payment app.Payment

	if err := r.DB.First(&payment, id).Error; err != nil {
		return app.Payment{}, err
	}

	return payment, nil
}

func (r *PaymentRepository) GetPaymentsByLeaseAcount(leaseAccount string) ([]app.Payment, error) {
	var payments []app.Payment

	if err := r.DB.Where("lease_account_number = ?", leaseAccount).Order("due_date DESC").Find(&payments).Error; err != nil {
		return nil, err
	}

	return payments, nil
}

func (r *PaymentRepository) GetPaymentsByLeaseAccountCurrent(leaseAccount string) (app.Payment, error) {
	var payments app.Payment

	if err := r.DB.Where("lease_account_number = ? AND status = 'Pending'", leaseAccount).Order("number_of_payment ASC").First(&payments).Error; err != nil {
		return app.Payment{}, err
	}

	return payments, nil
}

func (r *PaymentRepository) CreatePayments(payments []app.Payment) ([]app.Payment, error) {

	if len(payments) == 0 {
		return nil, errors.New("no payments to create")
	}

	err := r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.CreateInBatches(&payments, len(payments)).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return payments, nil
}

func (r *PaymentRepository) CreatePaymentsTx(payments []app.Payment, tx *gorm.DB) ([]app.Payment, error) {

	if len(payments) == 0 {
		return nil, errors.New("no payments to create")
	}

	if err := tx.CreateInBatches(&payments, len(payments)).Error; err != nil {
		return nil, err
	}

	return payments, nil
}

func (r *PaymentRepository) CreatePayment(payment app.Payment) (app.Payment, error) {

	if err := r.DB.Create(&payment).Error; err != nil {
		return app.Payment{}, err
	}

	return payment, nil
}

func (r *PaymentRepository) UpdatePayment(id uint, payment app.Payment) (app.Payment, error) {

	var existingPayment app.Payment
	if err := r.DB.First(&existingPayment, id).Error; err != nil {
		return app.Payment{}, err
	}

	existingPayment.InterestAmount = payment.InterestAmount
	existingPayment.SurchargeAmount = payment.SurchargeAmount
	existingPayment.TotalAmount = payment.TotalAmount
	existingPayment.PaymentDate = payment.PaymentDate
	existingPayment.Status = payment.Status

	if err := r.DB.Save(&existingPayment).Error; err != nil {
		return app.Payment{}, err
	}

	return payment, nil
}

func (r *PaymentRepository) UpdatePaymentStatus(id uint, status string) (string, error) {

	if err := r.DB.Model(&app.Payment{}).Where("id = ?", id).Update("status", status).Error; err != nil {
		return "", err
	}

	return "Payment status updated successfully", nil
}
