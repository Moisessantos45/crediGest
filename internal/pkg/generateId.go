package pkg

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

func GenerarIDUnico() string {
	// Obtener timestamp actual en nanosegundos
	timestamp := time.Now().UnixNano()
	timestampStr := strconv.FormatInt(timestamp, 10)

	// Truncamos a los últimos 14 dígitos
	if len(timestampStr) > 14 {
		timestampStr = timestampStr[len(timestampStr)-14:]
	}

	// Crear generador local con semilla aleatoria
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	aleatorio := r.Intn(10000) // entre 0 y 9999
	aleatorioStr := fmt.Sprintf("%04d", aleatorio)

	return timestampStr + aleatorioStr
}
