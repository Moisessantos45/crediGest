package handlerspayment

import (
	"CrediGest/internal/app"
	"fmt"
	"math"
	"time"
)

func GeneratePayments(id uint, leaseAccountNumber string, numberOfPayments int, annualInterest float64, dateStarted time.Time, amountApproved float64) ([]app.Payment, error) {

	// Validaciones exhaustivas
	if numberOfPayments <= 0 {
		return nil, fmt.Errorf("number of payments must be greater than 0")
	}
	if annualInterest <= 0 {
		return nil, fmt.Errorf("annual interest rate must be positive")
	}
	if amountApproved <= 0 {
		return nil, fmt.Errorf("approved amount must be positive")
	}
	if dateStarted.IsZero() {
		return nil, fmt.Errorf("start date cannot be zero")
	}

	// Cálculo de la cuota mensual (método francés)
	monthlyInterest := (annualInterest / 100) / 12
	cuota := (amountApproved * monthlyInterest) /
		(1 - math.Pow(1+monthlyInterest, -float64(numberOfPayments)))

	payments := make([]app.Payment, numberOfPayments)
	remainingBalance := amountApproved

	// Generar cada pago
	for i := range payments {
		// 1. Cálculo preciso de componentes
		interest := remainingBalance * monthlyInterest
		principal := cuota - interest

		// 2. Manejo de redondeo financiero (evita errores de centavos)
		principalRounded := math.Round(principal*100) / 100
		interestRounded := math.Round(interest*100) / 100

		// 3. Ajuste final para el último pago (evita desfases)
		if i == len(payments)-1 {
			principalRounded = math.Round(remainingBalance*100) / 100
			cuota = principalRounded + interestRounded
		}

		// 4. Construcción estructurada del pago
		payments[i] = app.Payment{
			LeaseId:            id,
			LeaseAccountNumber: leaseAccountNumber,
			NumberOfPayment:    i + 1,
			PrincipalAmount:    principalRounded,
			InterestAmount:     interestRounded,
			TotalAmount:        math.Round(cuota*100) / 100,
			DueDate:            calculateDueDate(dateStarted, i+1),
			Status:             "Pending",
		}

		// 5. Actualización precisa del saldo
		remainingBalance -= principalRounded
	}

	return payments, nil
}

// Función auxiliar para calcular fechas de vencimiento
func calculateDueDate(startDate time.Time, paymentNumber int) time.Time {
	return startDate.AddDate(0, paymentNumber, 0) // Pago mensual
}
