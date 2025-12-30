package db

import "CrediGest/internal/app"

var Roles = []app.Role{
	{Name: "administrador", Description: "Todos los permisos"},
	{Name: "usuario", Description: "Permisos limitados"},
	{Name: "analista credito", Description: "Permisos para realizar analisis de los creditos"},
	{Name: "Contador", Description: "Permisos para realizar analisis de los pagos y contabilidad"},
}
