package easyturno

import "fmt"

type Motivo string

const (
	MotivoSinHorasContrato Motivo = "no tiene horas de contrato"
	MotivoSinPuestos       Motivo = "no sabe ocupar ningún puesto"
)

type TrabajadorInvalidoError struct {
	Nombre string
	Motivo Motivo
}

func (e *TrabajadorInvalidoError) Error() string {
	return fmt.Sprintf("%s %s", e.Nombre, e.Motivo)
}

type Trabajador struct {
	nombre                string
	horasMaximasSemanales uint
	habilidades           map[Puesto]struct{}
	indisponibilidad      map[Turno]struct{}
}

func NewTrabajador(nombre string, horasMaximasSemanales uint, habilidades []Puesto, indisponibilidad []Turno) (*Trabajador, error) {
	if horasMaximasSemanales == 0 {
		return nil, &TrabajadorInvalidoError{Nombre: nombre, Motivo: MotivoSinHorasContrato}
	}
	if len(habilidades) == 0 {
		return nil, &TrabajadorInvalidoError{Nombre: nombre, Motivo: MotivoSinPuestos}
	}

	trabajador := &Trabajador{
		nombre:                nombre,
		horasMaximasSemanales: horasMaximasSemanales,
		habilidades:           make(map[Puesto]struct{}, len(habilidades)),
		indisponibilidad:      make(map[Turno]struct{}, len(indisponibilidad)),
	}
	for _, puesto := range habilidades {
		trabajador.habilidades[puesto] = struct{}{}
	}
	for _, turno := range indisponibilidad {
		trabajador.indisponibilidad[turno] = struct{}{}
	}
	return trabajador, nil
}

func (t *Trabajador) sabeOcupar(puesto Puesto) bool {
	_, sabe := t.habilidades[puesto]
	return sabe
}

func (t *Trabajador) disponible(turno Turno) bool {
	_, noDisponible := t.indisponibilidad[turno]
	return !noDisponible
}
