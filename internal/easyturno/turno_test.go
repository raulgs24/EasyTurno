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
				{dia: Lunes, franja: FranjaManana},
				{dia: Lunes, franja: FranjaNoche},
				{dia: Miercoles, franja: FranjaManana},
				{dia: Miercoles, franja: FranjaNoche},
				{dia: Jueves, franja: FranjaManana},
				{dia: Jueves, franja: FranjaNoche},
				{dia: Viernes, franja: FranjaManana},
				{dia: Viernes, franja: FranjaNoche},
				{dia: Sabado, franja: FranjaManana},
				{dia: Sabado, franja: FranjaNoche},
				{dia: Domingo, franja: FranjaManana},
				{dia: Domingo, franja: FranjaNoche},
			},
			turnosDeLaSemana())
	})
}
