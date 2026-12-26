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

func TestEsNocheDeFinDeSemana(t *testing.T) {
	t.Run("el viernes por la noche lo es", func(t *testing.T) {
		assert.True(t, Turno{dia: Viernes, franja: FranjaNoche}.esNocheDeFinDeSemana())
	})

	t.Run("el sábado por la noche lo es", func(t *testing.T) {
		assert.True(t, Turno{dia: Sabado, franja: FranjaNoche}.esNocheDeFinDeSemana())
	})

	t.Run("el domingo por la noche lo es", func(t *testing.T) {
		assert.True(t, Turno{dia: Domingo, franja: FranjaNoche}.esNocheDeFinDeSemana())
	})

	t.Run("el jueves por la noche no, porque es entre semana", func(t *testing.T) {
		assert.False(t, Turno{dia: Jueves, franja: FranjaNoche}.esNocheDeFinDeSemana())
	})

	t.Run("el sábado por la mañana no, porque las mañanas son todas iguales", func(t *testing.T) {
		assert.False(t, Turno{dia: Sabado, franja: FranjaManana}.esNocheDeFinDeSemana())
	})
}
