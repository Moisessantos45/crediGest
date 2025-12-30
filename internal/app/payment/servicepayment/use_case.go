package servicepayment

import (
	"CrediGest/internal/app"
	"CrediGest/internal/app/payment"
	"errors"
	"time"
)

type PaymentService struct {
	repo payment.PaymentRepository
}

func NewPaymentService(repo payment.PaymentRepository) *PaymentService {
	return &PaymentService{
		repo: repo,
	}
}

func (s *PaymentService) GetAllPayments() ([]app.Payment, error) {
	return s.repo.GetAllPayments()
}

func (s *PaymentService) GetPaymentsByLeaseID(lease uint) ([]app.Payment, error) {

	if lease == 0 {
		return nil, errors.New("lease ID cannot be zero")
	}

	return s.repo.GetPaymentsByLeaseID(lease)
}

func (s *PaymentService) GetPaymentByID(id uint) (app.Payment, error) {

	if id == 0 {
		return app.Payment{}, errors.New("payment ID cannot be zero")
	}

	return s.repo.GetPaymentByID(id)
}

func (s *PaymentService) CreatePayments(payments []app.Payment) ([]app.Payment, error) {
	if len(payments) == 0 {
		return nil, errors.New("no payments to create")
	}

	// Validate each payment
	for _, item := range payments {
		err := payment.ValidatePayment(item)
		if err != nil {
			return nil, err
		}
	}

	createdPayments, err := s.repo.CreatePayments(payments)
	if err != nil {
		return nil, err
	}

	return createdPayments, nil
}

func (s *PaymentService) UpdatePayment(id uint, data app.Payment) (app.Payment, error) {
	if id == 0 {
		return app.Payment{}, errors.New("payment ID cannot be zero")
	}

	// Validate the payment before updating
	err := payment.ValidatePayment(data)
	if err != nil {
		return app.Payment{}, err
	}

	updatedPayment, err := s.repo.UpdatePayment(id, data)
	if err != nil {
		return app.Payment{}, err
	}

	return updatedPayment, nil
}

func (s *PaymentService) MakePayment(leaseAccountNumber string) (app.Payment, error) {
	if leaseAccountNumber == "" {
		return app.Payment{}, errors.New("lease account number cannot be empty")
	}

	payment, err := s.repo.GetPaymentsByLeaseAccountCurrent(leaseAccountNumber)
	if err != nil {
		return app.Payment{}, err
	}

	payment.Status = "Paid"
	payment.PaymentDate = time.Now()

	updatepayment, err := s.repo.UpdatePayment(payment.Id, payment)

	return updatepayment, nil
}
