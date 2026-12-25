package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestTurnosDeLaSemana(t *testing.T) {
	t.Run("hay dos turnos cada día y ninguno el martes", func(t *testing.T) {
		assert.Equal(t,
			[]Turno{
				{dia: Lunes, franja: FranjaDia},
				{dia: Lunes, franja: FranjaNoche},
				{dia: Miercoles, franja: FranjaDia},
				{dia: Miercoles, franja: FranjaNoche},
				{dia: Jueves, franja: FranjaDia},
				{dia: Jueves, franja: FranjaNoche},
				{dia: Viernes, franja: FranjaDia},
				{dia: Viernes, franja: FranjaNoche},
				{dia: Sabado, franja: FranjaDia},
				{dia: Sabado, franja: FranjaNoche},
				{dia: Domingo, franja: FranjaDia},
				{dia: Domingo, franja: FranjaNoche},
			},
			turnosDeLaSemana())
	})
}