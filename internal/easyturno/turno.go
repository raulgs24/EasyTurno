package easyturno

import "slices"

type Dia string

const (
	Lunes     Dia = "Lunes"
	Miercoles Dia = "Miércoles"
	Jueves    Dia = "Jueves"
	Viernes   Dia = "Viernes"
	Sabado    Dia = "Sábado"
	Domingo   Dia = "Domingo"
)

type Franja string

const (
	FranjaManana Franja = "Mañana"
	FranjaNoche  Franja = "Noche"
)

type Turno struct {
	dia    Dia
	franja Franja
}

var diasDeLaSemana = []Dia{Lunes, Miercoles, Jueves, Viernes, Sabado, Domingo}

var diasDeFinDeSemana = []Dia{Viernes, Sabado, Domingo}

var franjasDelDia = []Franja{FranjaManana, FranjaNoche}

func turnosDeLaSemana() []Turno {
	turnos := make([]Turno, 0, len(diasDeLaSemana)*len(franjasDelDia))
	for _, dia := range diasDeLaSemana {
		for _, franja := range franjasDelDia {
			turnos = append(turnos, Turno{dia: dia, franja: franja})
		}
	}
	return turnos
}

func (t Turno) esNocheDeFinDeSemana() bool {
	return t.franja == FranjaNoche && slices.Contains(diasDeFinDeSemana, t.dia)
}
