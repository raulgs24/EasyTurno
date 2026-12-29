package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestTurnosDeLaSemana(t *testing.T) {
	t.Run("hay dos turnos cada día y ninguno el martes", func(t *testing.T) {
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
