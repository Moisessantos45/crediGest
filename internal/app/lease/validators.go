package lease

import (
	"CrediGest/internal/app"
	"errors"
	"strings"
)

func ValidateLease(lease app.Lease) error {

	if len(strings.TrimSpace(lease.AccountNumber)) == 0 {
		return errors.New("account number cannot be empty")
	}

	if lease.CreditId == 0 {
		return errors.New("credit ID cannot be zero")
	}

	if lease.UserId == 0 {
		return errors.New("user ID cannot be zero")
	}

	if lease.AmountApproved <= 0 {
		return errors.New("amount approved must be greater than zero")
	}

	if lease.AnnualInterest < 0 {
		return errors.New("annual interest cannot be negative")
	}

	if lease.NumberOfPayments <= 0 {
		return errors.New("number of payments must be greater than zero")
	}

	if lease.DateStarted.IsZero() || lease.DateFinished.IsZero() {
		return errors.New("start and finish dates cannot be zero")
	}

	return nil
}
