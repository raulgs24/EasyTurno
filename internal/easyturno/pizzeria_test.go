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

	t.Run("las noches de viernes, sábado y domingo hace falta más gente", func(t *testing.T) {
		assert.Equal(t, nocheFinDeSemana, pizzeria.demandaDe(Turno{dia: Viernes, franja: FranjaNoche}))
		assert.Equal(t, nocheFinDeSemana, pizzeria.demandaDe(Turno{dia: Sabado, franja: FranjaNoche}))
		assert.Equal(t, nocheFinDeSemana, pizzeria.demandaDe(Turno{dia: Domingo, franja: FranjaNoche}))
	})

	t.Run("el jueves por la noche y el sábado por la mañana, la habitual", func(t *testing.T) {
		assert.Equal(t, habitual, pizzeria.demandaDe(Turno{dia: Jueves, franja: FranjaNoche}))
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
	t.Run("a quien no tiene turnos de contrato no se le da de alta", func(t *testing.T) {
		pizzeria := nuevaPizzeria(t)

		err := pizzeria.DaDeAlta("Daniel Pérez Ruiz", 0, []Puesto{PuestoCocinero})

		assert.Equal[error](t, &TrabajadorInvalidoError{Nombre: "Daniel Pérez Ruiz", Motivo: MotivoSinTurnosContrato}, err)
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

func pizzeriaQueNecesita(t *testing.T, demanda Demanda) *Pizzeria {
	t.Helper()
	pizzeria, err := NewPizzeria(demanda, demanda)
	assert.NoError(t, err)
	return pizzeria
}

func TestPizzeriaCuadrar(t *testing.T) {
	lunesManana := Turno{dia: Lunes, franja: FranjaManana}

	t.Run("en el horno pone a quien sabe ocuparlo", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 5, []Puesto{PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Yeni Castro Mora": PuestoHorno}, cuadrante[lunesManana])
	})

	t.Run("no pone a más gente de la que hace falta", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 5, []Puesto{PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, 1, len(cuadrante[lunesManana]))
	})

	t.Run("nadie ocupa dos puestos en el mismo turno", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1, PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoCocinero, PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Sara Vega Luna": PuestoCocinero}, cuadrante[lunesManana])
	})

	t.Run("si Sara sabe cocina y horno y Dani solo cocina, Sara va al horno", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1, PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoCocinero, PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t,
			map[string]Puesto{"Sara Vega Luna": PuestoHorno, "Daniel Pérez Ruiz": PuestoCocinero},
			cuadrante[lunesManana])
	})

	t.Run("a un extra no lo pone el lunes por la mañana aunque falte gente", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoRepartidor: 1})
		assert.NoError(t, pizzeria.DaDeAltaExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{}, cuadrante[lunesManana])
	})

	t.Run("a un extra sí lo pone el viernes por la noche", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoRepartidor: 1})
		assert.NoError(t, pizzeria.DaDeAltaExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t,
			map[string]Puesto{"Lucía Moreno Gil": PuestoRepartidor},
			cuadrante[Turno{dia: Viernes, franja: FranjaNoche}])
	})

	t.Run("a quien no puede venir un turno no lo pone en ese turno", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{"Daniel Pérez Ruiz": {lunesManana}})

		assert.Equal(t, map[string]Puesto{}, cuadrante[lunesManana])
	})

	t.Run("quien falta por la mañana puede venir esa misma noche", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{"Daniel Pérez Ruiz": {lunesManana}})

		assert.Equal(t,
			map[string]Puesto{"Daniel Pérez Ruiz": PuestoCocinero},
			cuadrante[Turno{dia: Lunes, franja: FranjaNoche}])
	})
}

func TestPuestosQueNoSePuedenCubrir(t *testing.T) {
	domingoNoche := Turno{dia: Domingo, franja: FranjaNoche}

	t.Run("dice qué puesto, en qué turno y cuánta gente falta", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoTelefono: 2})
		assert.NoError(t, pizzeria.DaDeAlta("Belén Ramos Soto", 5, []Puesto{PuestoTelefono}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoTelefono}))

		_, sinCubrir, _ := pizzeria.Cuadrar(Ausencias{"Sara Vega Luna": {domingoNoche}})

		assert.Equal(t,
			[]PuestoSinCubrir{{turno: domingoNoche, puesto: PuestoTelefono, faltan: 1}},
			sinCubrir)
	})

	t.Run("si hay gente para todo no falta nada", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 5, []Puesto{PuestoHorno}))

		_, sinCubrir, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Zero(t, sinCubrir)
	})
}

func TestRepartoDeTurnos(t *testing.T) {
	lunesManana := Turno{dia: Lunes, franja: FranjaManana}
	lunesNoche := Turno{dia: Lunes, franja: FranjaNoche}

	t.Run("da el turno a quien más le falta para llegar a su contrato", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 2, []Puesto{PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Sara Vega Luna": PuestoHorno}, cuadrante[lunesManana])
	})

	t.Run("con el mismo contrato, quien ya ha trabajado deja paso a la otra", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 5, []Puesto{PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Yeni Castro Mora": PuestoHorno}, cuadrante[lunesManana])
		assert.Equal(t, map[string]Puesto{"Sara Vega Luna": PuestoHorno}, cuadrante[lunesNoche])
	})
}

func TestTurnosQueFaltanParaElContrato(t *testing.T) {
	t.Run("dice quién no llega a su contrato y cuántos turnos le faltan", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoRepartidor: 1})
		assert.NoError(t, pizzeria.DaDeAltaExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor}))

		_, _, porDebajo := pizzeria.Cuadrar(Ausencias{"Lucía Moreno Gil": {{dia: Viernes, franja: FranjaNoche}}})

		assert.Equal(t, map[string]int{"Lucía Moreno Gil": 1}, porDebajo)
	})

	t.Run("quien hace más turnos que los de su contrato no aparece", func(t *testing.T) {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 5, []Puesto{PuestoHorno}))

		_, _, porDebajo := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]int{}, porDebajo)
	})
}
