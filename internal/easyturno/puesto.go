package easyturno

import "slices"

type Puesto string

const (
	PuestoCocinero   Puesto = "Cocinero"
	PuestoRepartidor Puesto = "Repartidor"
	PuestoHorno      Puesto = "Horno"
	PuestoTelefono   Puesto = "Telefono"
)

var puestosDelLocal = []Puesto{PuestoCocinero, PuestoRepartidor, PuestoHorno, PuestoTelefono}

func posicionDelPuesto(puesto Puesto) int {
	return slices.Index(puestosDelLocal, puesto)
}
