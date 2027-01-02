package easyturno

import "fmt"

type Motivo string

const (
	MotivoSinTurnosContrato Motivo = "no tiene turnos de contrato"
	MotivoSinPuestos        Motivo = "no sabe ocupar ningún puesto"
)

type TrabajadorInvalidoError struct {
	Nombre string
	Motivo Motivo
}

func (e *TrabajadorInvalidoError) Error() string {
	return fmt.Sprintf("%s %s", e.Nombre, e.Motivo)
}

type Trabajador struct {
	nombreCompleto   string
	turnosDeContrato uint
	habilidades      map[Puesto]struct{}
	extra            bool
}

func newTrabajador(nombreCompleto string, turnosDeContrato uint, habilidades []Puesto) (Trabajador, error) {
	if turnosDeContrato == 0 {
		return Trabajador{}, &TrabajadorInvalidoError{Nombre: nombreCompleto, Motivo: MotivoSinTurnosContrato}
	}
	if len(habilidades) == 0 {
		return Trabajador{}, &TrabajadorInvalidoError{Nombre: nombreCompleto, Motivo: MotivoSinPuestos}
	}

	trabajador := Trabajador{
		nombreCompleto:   nombreCompleto,
		turnosDeContrato: turnosDeContrato,
		habilidades:      make(map[Puesto]struct{}, len(habilidades)),
	}
	for _, puesto := range habilidades {
		trabajador.habilidades[puesto] = struct{}{}
	}
	return trabajador, nil
}

func newExtra(nombreCompleto string, turnosDeContrato uint, habilidades []Puesto) (Trabajador, error) {
	trabajador, err := newTrabajador(nombreCompleto, turnosDeContrato, habilidades)
	if err != nil {
		return Trabajador{}, err
	}
	trabajador.extra = true
	return trabajador, nil
}

func (t Trabajador) sabeOcupar(puesto Puesto) bool {
	_, sabe := t.habilidades[puesto]
	return sabe
}

func (t Trabajador) puedeTrabajar(turno Turno) bool {
	return !t.extra || turno.esNocheDeFinDeSemana()
}
