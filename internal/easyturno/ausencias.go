package easyturno

import "slices"

type Ausencias map[string][]Turno

func (a Ausencias) falta(nombreCompleto string, turno Turno) bool {
	return slices.Contains(a[nombreCompleto], turno)
}
