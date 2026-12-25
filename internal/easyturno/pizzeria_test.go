package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestDemandaDe(t *testing.T) {
	habitual := Demanda{PuestoCocinero: 3, PuestoHorno: 1, PuestoTelefono: 1, PuestoRepartidor: 4}
	nocheFinDeSemana := Demanda{PuestoCocinero: 6, PuestoHorno: 1, PuestoTelefono: 2, PuestoRepartidor: 5}
	pizzeria := NewPizzeria(habitual, nocheFinDeSemana)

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
