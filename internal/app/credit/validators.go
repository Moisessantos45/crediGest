package credit

import (
	"CrediGest/internal/app"
	"errors"
)

func ValidateStatusRequestUser(credit app.Credit) (bool, error) {
	// 1. Validar el monto solicitado
	if credit.RequestedAmount > 100000 {
		return false, errors.New("El monto solicitado no puede ser mayor a 100,000.")
	}

	// 2. Validar el plazo
	if credit.TermMonths > 50 {
		return false, errors.New("El plazo no puede ser mayor a 60 meses.")
	}

	// 3. Validar los ingresos (regla simple)
	// El pago mensual no puede exceder el 30% de los ingresos del cliente.
	// Para el demo, el cálculo del pago mensual puede ser una estimación.

	// Suponemos una tasa de interés simple del 12% anual (1% mensual) para la simulación
	interestRate := 0.01 // 1% mensual
	// Pago mensual estimado (capital + interés)
	monthlyPaymentEstimate := (credit.RequestedAmount / float64(credit.TermMonths)) + (credit.RequestedAmount * interestRate)

	if monthlyPaymentEstimate > (credit.MonthlyIncome * 0.3) {
		return false, errors.New("El pago mensual estimado no puede exceder el 30% de los ingresos mensuales del cliente.")
	}

	// Si todas las reglas se cumplen, la solicitud es aprobada
	return true, nil
}

func ValidateCredit(credit app.Credit) error {

	if credit.UserId == 0 {
		return errors.New("El ID de usuario no puede ser cero")
	}

	if credit.RequestedAmount <= 0 {
		return errors.New("El monto solicitado debe ser mayor a cero")
	}

	if credit.TermMonths <= 0 {
		return errors.New("El plazo en meses debe ser mayor a cero")
	}

	if credit.MonthlyIncome <= 0 {
		return errors.New("Los ingresos mensuales deben ser mayores a cero")
	}

	if credit.Status != "Pending" && credit.Status != "Approved" && credit.Status != "Rejected" {
		return errors.New("Estado inválido, debe ser 'Pending', 'Approved' o 'Rejected'")
	}

	return nil
}
