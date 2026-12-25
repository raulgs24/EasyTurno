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
}

func NewTrabajador(nombre string, horasMaximasSemanales uint, habilidades []Puesto) (*Trabajador, error) {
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
	}
	for _, puesto := range habilidades {
		trabajador.habilidades[puesto] = struct{}{}
	}
	return trabajador, nil
}

func (t *Trabajador) sabeOcupar(puesto Puesto) bool {
	_, sabe := t.habilidades[puesto]
	return sabe
}