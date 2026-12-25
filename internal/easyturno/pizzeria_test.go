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

func nuevaPizzeria(t *testing.T) *Pizzeria {
	t.Helper()
	pizzeria, err := NewPizzeria(Demanda{PuestoCocinero: 3}, Demanda{PuestoCocinero: 6})
	assert.NoError(t, err)
	return pizzeria
}

func TestDaDeAlta(t *testing.T) {
	t.Run("el trabajador queda guardado en la pizzería", func(t *testing.T) {
		pizzeria := nuevaPizzeria(t)

		err := pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero})

		assert.NoError(t, err)
		assert.Equal(t,
			[]Trabajador{{
				nombreCompleto:   "Daniel Pérez Ruiz",
				turnosDeContrato: 5,
				habilidades:      map[Puesto]struct{}{PuestoCocinero: {}},
			}},
			pizzeria.trabajadores)

	})

	t.Run("a quien no sabe ocupar ningún puesto no se le da de alta", func(t *testing.T) {
		pizzeria := nuevaPizzeria(t)

		err := pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, nil)

		assert.Equal[error](t, &TrabajadorInvalidoError{Nombre: "Daniel Pérez Ruiz", Motivo: MotivoSinPuestos}, err)
		assert.Zero(t, pizzeria.trabajadores)
	})

	t.Run("a la misma persona no se le da de alta dos veces", func(t *testing.T) {
		pizzeria := nuevaPizzeria(t)
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		err := pizzeria.DaDeAlta("Daniel Pérez Ruiz", 3, []Puesto{PuestoRepartidor})

		assert.IsError(t, err, ErrTrabajadorRepetido)
		assert.Equal(t, 1, len(pizzeria.trabajadores))
	})

	t.Run("dos personas con el mismo nombre y distintos apellidos sí caben", func(t *testing.T) {
		pizzeria := nuevaPizzeria(t)
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		err := pizzeria.DaDeAlta("Daniel Gómez Vega", 3, []Puesto{PuestoRepartidor})

		assert.NoError(t, err)
		assert.Equal(t, 2, len(pizzeria.trabajadores))
	})

}

func TestDaDeAltaExtra(t *testing.T) {
	t.Run("queda guardado en la pizzería como extra", func(t *testing.T) {
		pizzeria := nuevaPizzeria(t)

		err := pizzeria.DaDeAltaExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor})

		assert.NoError(t, err)
		assert.Equal(t,
			[]Trabajador{{
				nombreCompleto:   "Lucía Moreno Gil",
				turnosDeContrato: 3,
				habilidades:      map[Puesto]struct{}{PuestoRepartidor: {}},
				extra:            true,
			}},
			pizzeria.trabajadores)
	})

	t.Run("quien ya trabaja en la pizzería no puede entrar también como extra", func(t *testing.T) {
		pizzeria := nuevaPizzeria(t)
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		err := pizzeria.DaDeAltaExtra("Daniel Pérez Ruiz", 3, []Puesto{PuestoCocinero})

		assert.IsError(t, err, ErrTrabajadorRepetido)
		assert.Equal(t, 1, len(pizzeria.trabajadores))
	})
}
