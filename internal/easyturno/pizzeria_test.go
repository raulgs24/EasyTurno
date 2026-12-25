package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestNewPizzeria(t *testing.T) {
	demanda := Demanda{PuestoCocinero: 1}

	t.Run("sin la gente habitual no se puede crear", func(t *testing.T) {
		_, err := NewPizzeria(nil, demanda)

		assert.IsError(t, err, ErrSinDemandaHabitual)
	})

	t.Run("sin la gente de las noches de fin de semana no se puede crear", func(t *testing.T) {
		_, err := NewPizzeria(demanda, nil)

		assert.IsError(t, err, ErrSinDemandaNocheFinDeSemana)
	})
}
func TestDemandaDe(t *testing.T) {
	habitual := Demanda{PuestoCocinero: 3, PuestoHorno: 1, PuestoTelefono: 1, PuestoRepartidor: 4}
	nocheFinDeSemana := Demanda{PuestoCocinero: 6, PuestoHorno: 1, PuestoTelefono: 2, PuestoRepartidor: 5}
	pizzeria, err := NewPizzeria(habitual, nocheFinDeSemana)
	assert.NoError(t, err)

	t.Run("el viernes por la noche hace falta la gente de fin de semana", func(t *testing.T) {
		assert.Equal(t, nocheFinDeSemana, pizzeria.demandaDe(Turno{dia: Viernes, franja: FranjaNoche}))
	})

	t.Run("el lunes por la noche hace falta la gente habitual", func(t *testing.T) {
		assert.Equal(t, habitual, pizzeria.demandaDe(Turno{dia: Lunes, franja: FranjaNoche}))
	})

	t.Run("el sábado por la mañana hace falta la gente habitual", func(t *testing.T) {
		assert.Equal(t, habitual, pizzeria.demandaDe(Turno{dia: Sabado, franja: FranjaManana}))
	})
}
