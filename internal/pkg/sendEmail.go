package pkg

import (
	"net/smtp"
	"os"
)

func SendEmail() error {
	from := os.Getenv("EMAIL_ADDRESS")      // Reemplaza con tu dirección de correo electrónico
	password := os.Getenv("EMAIL_PASSWORD") // Reemplaza con tu contraseña de correo electrónico
	// Reemplaza con el destinatario
	toEmailAddress := "santosxphdz34@gmail.com"
	to := []string{toEmailAddress}

	host := "smtp.gmail.com"
	port := "587"
	address := host + ":" + port

	subject := "Subject: Este es un correo de prueba\n"
	body := "Este es el cuerpo del correo."
	message := []byte(subject + body)

	auth := smtp.PlainAuth("", from, password, host)

	err := smtp.SendMail(address, auth, from, to, message)
	if err != nil {
		return err
	}

	return nil
}
