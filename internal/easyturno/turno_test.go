package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/smartystreets/goconvey/convey"
)

func TestTurnosDeLaSemana(t *testing.T) {
	convey.Convey("Hay dos turnos cada día y ninguno el martes", t, func() {
		assert.Equal(t,
			[]Turno{
				{Dia: Lunes, Franja: FranjaManana},
				{Dia: Lunes, Franja: FranjaNoche},
				{Dia: Miercoles, Franja: FranjaManana},
				{Dia: Miercoles, Franja: FranjaNoche},
				{Dia: Jueves, Franja: FranjaManana},
				{Dia: Jueves, Franja: FranjaNoche},
				{Dia: Viernes, Franja: FranjaManana},
				{Dia: Viernes, Franja: FranjaNoche},
				{Dia: Sabado, Franja: FranjaManana},
				{Dia: Sabado, Franja: FranjaNoche},
				{Dia: Domingo, Franja: FranjaManana},
				{Dia: Domingo, Franja: FranjaNoche},
			},
			turnosDeLaSemana())
	})
}
