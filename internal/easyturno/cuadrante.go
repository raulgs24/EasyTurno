package easyturno

import (
	"cmp"
	"slices"
)

type Cuadrante map[Turno]map[string]Puesto

func (c Cuadrante) turnosDe(nombreCompleto string) int {
	turnos := 0
	for _, ocupados := range c {
		if _, trabaja := ocupados[nombreCompleto]; trabaja {
			turnos++
		}
	}
	return turnos
}

func (c Cuadrante) turnosPendientes(trabajador Trabajador) int {
	return int(trabajador.turnosDeContrato) - c.turnosDe(trabajador.nombreCompleto)
}

func (c Cuadrante) ordenaPorTurnosPendientes(trabajadores []Trabajador) {
	slices.SortStableFunc(trabajadores, func(a, b Trabajador) int {
		return cmp.Compare(c.turnosPendientes(b), c.turnosPendientes(a))
	})
}

type PuestoSinCubrir struct {
	turno  Turno
	puesto Puesto
	faltan uint
}
