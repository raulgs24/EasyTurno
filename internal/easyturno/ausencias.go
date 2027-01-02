package easyturno

import "slices"

type Ausencias map[string][]Turno

func (a Ausencias) falta(nombreCompleto string, turno Turno) bool {
	return slices.Contains(a[nombreCompleto], turno)
}

func (a Ausencias) puedeVenir(trabajador Trabajador, turno Turno) bool {
	return trabajador.puedeTrabajar(turno) && !a.falta(trabajador.nombreCompleto, turno)
}
