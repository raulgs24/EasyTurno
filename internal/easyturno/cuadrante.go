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

type relevo struct {
	turno Turno
	sale  string
}

func (c Cuadrante) trabaja(trabajador Trabajador, turno Turno) bool {
	_, trabaja := c[turno][trabajador.nombreCompleto]
	return trabaja
}

func (c Cuadrante) cambia(turno Turno, sale, entra Trabajador) {
	c[turno][entra.nombreCompleto] = c[turno][sale.nombreCompleto]
	delete(c[turno], sale.nombreCompleto)
}
