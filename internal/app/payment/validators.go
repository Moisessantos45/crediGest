package payment

import (
	"CrediGest/internal/app"
	"errors"
)

func ValidatePayment(payment app.Payment) error {

	if payment.LeaseId == 0 {
		return errors.New("lease ID cannot be zero")
	}

	if payment.NumberOfPayment <= 0 {
		return errors.New("number of payment must be greater than zero")
	}

	if payment.PrincipalAmount < 0 {
		return errors.New("principal amount cannot be negative")
	}

	if payment.InterestAmount < 0 {
		return errors.New("interest amount cannot be negative")
	}

	if payment.SurchargeAmount < 0 {
		return errors.New("surcharge amount cannot be negative")
	}

	if payment.TotalAmount < 0 {
		return errors.New("total amount cannot be negative")
	}

	if payment.DueDate.IsZero() {
		return errors.New("due date cannot be zero")
	}

	if !payment.PaymentDate.IsZero() && payment.PaymentDate.Before(payment.DueDate) {
		return errors.New("payment date cannot be before due date")
	}

	if payment.Status != "Pending" && payment.Status != "Paid" && payment.Status != "Due" {
		return errors.New("status must be one of 'Pending', 'Paid', or 'Due'")
	}

	return nil
}
