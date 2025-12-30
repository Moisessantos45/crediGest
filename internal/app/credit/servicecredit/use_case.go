package servicecredit

import (
	"CrediGest/internal/app"
	"CrediGest/internal/app/credit"
	"CrediGest/internal/app/lease"
	"CrediGest/internal/app/payment"
	"CrediGest/internal/app/payment/handlerspayment"
	"CrediGest/internal/pkg"
	"errors"
	"fmt"
	"time"
)

type CreditService struct {
	repo         credit.CreditRepository
	repoLeases   lease.LeaseRepository
	repoPayments payment.PaymentRepository
}

func NewCreditService(r credit.CreditRepository, rLease lease.LeaseRepository) *CreditService {
	return &CreditService{repo: r, repoLeases: rLease}
}

func (s *CreditService) GetAllCredits() ([]app.Credit, error) {
	return s.repo.GetAllCredits()
}

func (s *CreditService) GetCreditByID(id uint) (app.Credit, error) {
	if id == 0 {
		return app.Credit{}, errors.New("Id no puede ser cero")
	}

	return s.repo.GetCreditByID(id)
}

func (s *CreditService) GetCreditsByUserID(userID uint) ([]app.Credit, error) {
	if userID == 0 {
		return nil, errors.New("Id de usuario no puede ser cero")
	}

	return s.repo.GetCreditsByUserID(userID)
}

func (s *CreditService) CreateCredit(data app.Credit) (app.Credit, error) {

	data.Status = "Pending"          // Asignar estado por defecto a "Pending"
	data.RequestDate = time.Now()    // Asignar fecha de solicitud actual
	data.ApprovalRejectionDate = nil // Inicializar fecha de aprobación/rechazo como nil

	err := credit.ValidateCredit(data)
	if err != nil {
		return app.Credit{}, err
	}

	return s.repo.CreateCredit(data)
}

func (s *CreditService) ApproveCredit(id uint) (app.Credit, error) {
	// Validación inicial
	if id == 0 {
		return app.Credit{}, errors.New("ID no puede ser cero")
	}

	// Obtener el crédito
	data, err := s.repo.GetCreditByID(id)
	if err != nil {
		return app.Credit{}, err
	}

	if data.Status != "Pending" {
		return app.Credit{}, fmt.Errorf("el crédito con ID %d no está en estado 'Pending'", id)
	}

	// Validar el crédito
	status, err := credit.ValidateStatusRequestUser(data)
	if err != nil || !status {
		if !status && err == nil {
			err = errors.New("crédito rechazado: no cumple los requisitos")
		}

		data.Status = "Rejected"
		data.ReasonRejection = err.Error()

		if _, err = s.repo.UpdateCredit(id, data); err != nil {
			return app.Credit{}, err
		}
		return data, nil
	}

	// Iniciar transacción
	tx, err := s.repo.BeginTransaction()
	if err != nil {
		return app.Credit{}, fmt.Errorf("no se pudo iniciar transacción: %w", err)
	}

	// Defer para rollback en caso de error
	var transactionCompleted bool
	defer func() {
		if !transactionCompleted {
			tx.Rollback()
		}
	}()

	// Actualizar crédito
	data.Status = "Approved"
	data.ReasonRejection = "sin comentarios"
	if data, err = s.repo.UpdateCreditTx(tx, id, data); err != nil {
		return app.Credit{}, fmt.Errorf("error actualizando crédito: %w", err)
	}

	// Crear lease
	leaseData := app.Lease{
		AccountNumber:    pkg.GenerarIDUnico(),
		CreditId:         data.Id,
		UserId:           data.UserId,
		AmountApproved:   data.RequestedAmount,
		RemainingBalance: data.RequestedAmount,
		AnnualInterest:   12.5,
		NumberOfPayments: 12,
		DateStarted:      time.Now(),
		DateFinished:     time.Now().AddDate(0, 12, 0),
	}

	if leaseData, err = s.repoLeases.CreateLeaseTx(leaseData, tx); err != nil {
		return app.Credit{}, fmt.Errorf("error creando lease: %w", err)
	}

	// Generar PDF (fuera de transacción)
	filename, err := pkg.GeneratePdf(leaseData, data)
	if err != nil {
		return app.Credit{}, fmt.Errorf("error generando PDF: %w", err)
	}

	// Actualizar lease con URL
	leaseData.UrlDocument = filename
	if _, err = s.repoLeases.UpdateLeaseTx(tx, leaseData.Id, leaseData); err != nil {
		return app.Credit{}, fmt.Errorf("error actualizando lease: %w", err)
	}

	// Generar pagos
	payments, err := handlerspayment.GeneratePayments(
		leaseData.Id,
		leaseData.AccountNumber,
		leaseData.NumberOfPayments,
		leaseData.AnnualInterest,
		leaseData.DateStarted,
		leaseData.AmountApproved,
	)

	if err != nil {
		return app.Credit{}, fmt.Errorf("error generando pagos: %w", err)
	}

	if _, err = s.repoPayments.CreatePaymentsTx(payments, tx); err != nil {
		return app.Credit{}, fmt.Errorf("error creando pagos: %w", err)
	}

	// Commit de la transacción
	if err = tx.Commit().Error; err != nil {
		return app.Credit{}, fmt.Errorf("error confirmando transacción: %w", err)
	}
	transactionCompleted = true

	return data, nil
}

func (s *CreditService) UpdateCreditStatus(id uint, data app.Credit) (app.Credit, error) {
	if id == 0 {
		return app.Credit{}, errors.New("Id no puede ser cero")
	}

	err := credit.ValidateCredit(data)
	if err != nil {
		return app.Credit{}, err
	}

	if data.Status != "Approved" && data.Status != "Rejected" {
		return app.Credit{}, errors.New("El estado debe ser 'Approved' o 'Rejected'")
	}

	if data.ApprovalRejectionDate == nil {
		now := time.Now()
		data.ApprovalRejectionDate = &now
	}

	return s.repo.UpdateCredit(id, data)
}
