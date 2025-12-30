package pkg

import (
	"CrediGest/internal/app"
	"fmt"
	"log"
	"path/filepath"
	"strconv"

	"github.com/jung-kurt/gofpdf"
)

func GeneratePdf(lease app.Lease, credit app.Credit) (string, error) {

	// // --- Configuración inicial del PDF ---
	pdf := gofpdf.New("P", "mm", "Letter", "")
	pdf.AddPage()
	pdf.SetMargins(20, 20, 20) // Establecer márgenes

	// --- Encabezado ---
	pdf.SetFont("Times", "B", 24)
	pdf.SetY(30) // Posicionar el cursor
	pdf.Cell(0, 10, "CONTRATO DE ARRENDAMIENTO")
	pdf.SetY(40)
	pdf.SetFont("Times", "", 12)
	pdf.Cell(0, 10, "Credigest S.A. de C.V.")
	pdf.Line(20, 50, 190, 50) // Línea divisoria
	pdf.Ln(15)

	// --- Párrafo de inicio ---
	pdf.SetFont("Times", "", 12)
	text := fmt.Sprintf(
		"Este contrato es celebrado en la Ciudad de México, en la fecha de %s, entre Credigest S.A. de C.V., en adelante \"El Arrendador\", y %s, con identificación número %s, en adelante \"El Arrendatario\".",
		lease.DateStarted.Format("02 de enero de 2006"), lease.User.Name, lease.AccountNumber,
	)
	pdf.MultiCell(0, 7, text, "0", "J", false) // MultiCell para párrafos largos
	pdf.Ln(10)

	// --- Sección de Detalles del Contrato ---
	pdf.SetFont("Times", "B", 14)
	pdf.Cell(0, 10, "DETALLES DEL CONTRATO")
	pdf.Line(20, pdf.GetY()+10, 190, pdf.GetY()+10)
	pdf.Ln(15)

	// --- Tabla de detalles (simulada con celdas) ---
	pdf.SetFont("Times", "", 12)
	// Primer fila
	pdf.CellFormat(50, 7, "Número de Cuenta", "1", 0, "", false, 0, "")
	pdf.CellFormat(0, 7, lease.AccountNumber, "1", 1, "", false, 0, "") // '1' al final para salto de línea
	// Segunda fila
	amountStr := strconv.FormatFloat(lease.AmountApproved, 'f', 2, 64)
	pdf.CellFormat(50, 7, "Monto Aprobado", "1", 0, "", false, 0, "")
	pdf.CellFormat(0, 7, "$"+amountStr, "1", 1, "", false, 0, "")
	// Tercera fila
	annualInterestStr := strconv.FormatFloat(lease.AnnualInterest, 'f', 2, 64)
	pdf.CellFormat(50, 7, "Interés Anual", "1", 0, "", false, 0, "")
	pdf.CellFormat(0, 7, annualInterestStr+"%", "1", 1, "", false, 0, "")
	// ... Continuar para el resto de los campos

	pdf.Ln(10)

	// --- Cláusulas ---
	pdf.SetFont("Times", "B", 14)
	pdf.Cell(0, 10, "CLÁUSULAS")
	pdf.Line(20, pdf.GetY()+10, 190, pdf.GetY()+10)
	pdf.Ln(15)

	pdf.SetFont("Times", "", 12)
	pdf.MultiCell(0, 7, "PRIMERA. El Arrendatario se compromete a realizar los pagos mensuales...", "0", "J", false)
	pdf.Ln(5)
	pdf.MultiCell(0, 7, "SEGUNDA. El incumplimiento en el pago de dos o más mensualidades...", "0", "J", false)
	pdf.Ln(5)
	pdf.MultiCell(0, 7, "TERCERA. El Arrendador se reserva el derecho de modificar los términos del contrato...", "0", "J", false)
	pdf.Ln(25)

	// --- Firmas ---
	pdf.SetY(pdf.GetY() + 20)
	pdf.CellFormat(80, 5, lease.User.Name, "T", 0, "C", false, 0, "")
	pdf.CellFormat(30, 5, "", "", 0, "C", false, 0, "")
	pdf.CellFormat(80, 5, "Credigest S.A. de C.V.", "T", 1, "C", false, 0, "")
	pdf.CellFormat(80, 5, "El Arrendatario", "", 0, "C", false, 0, "")
	pdf.CellFormat(30, 5, "", "", 0, "C", false, 0, "")
	pdf.CellFormat(80, 5, "El Arrendador", "", 1, "C", false, 0, "")

	// --- Generar el archivo PDF ---
	directory := "storage/leases"
	filename := fmt.Sprintf("contrato_gofpdf_%s.pdf", lease.AccountNumber)
	fullPath := filepath.Join(directory, filename)
	err := pdf.OutputFileAndClose(fullPath)
	if err != nil {
		log.Fatalf("Error al generar el PDF con GoFPDF: %v", err)
	}

	fmt.Printf("¡Contrato generado exitosamente con GoFPDF! Archivo: %s\n", "contrato_gofpdf.pdf")
	return fullPath, nil
}
