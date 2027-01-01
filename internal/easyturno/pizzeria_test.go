package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/smartystreets/goconvey/convey"
)

func TestSinLaGenteHabitualNoHayPizzeria(t *testing.T) {
	convey.Convey("Sin la gente habitual no se puede crear la pizzería", t, func() {
		_, err := NewPizzeria(nil, Demanda{PuestoCocinero: 1})

		assert.IsError(t, err, ErrSinDemandaHabitual)
	})
}

func TestSinLaGenteDeFinDeSemanaNoHayPizzeria(t *testing.T) {
	convey.Convey("Sin la gente de las noches de fin de semana no se puede crear la pizzería", t, func() {
		_, err := NewPizzeria(Demanda{PuestoCocinero: 1}, nil)

		assert.IsError(t, err, ErrSinDemandaNocheFinDeSemana)
	})
}

func TestDemandaDe(t *testing.T) {
	convey.Convey("Solo hace falta más gente las noches de viernes, sábado y domingo", t, func() {
		habitual := Demanda{PuestoCocinero: 3, PuestoHorno: 1, PuestoTelefono: 1, PuestoRepartidor: 4}
		nocheFinDeSemana := Demanda{PuestoCocinero: 6, PuestoHorno: 1, PuestoTelefono: 2, PuestoRepartidor: 5}

		pizzeria, err := NewPizzeria(habitual, nocheFinDeSemana)

		assert.NoError(t, err)
		assert.Equal(t, nocheFinDeSemana, pizzeria.demandaDe(Turno{dia: Viernes, franja: FranjaNoche}))
		assert.Equal(t, nocheFinDeSemana, pizzeria.demandaDe(Turno{dia: Sabado, franja: FranjaNoche}))
		assert.Equal(t, nocheFinDeSemana, pizzeria.demandaDe(Turno{dia: Domingo, franja: FranjaNoche}))
		assert.Equal(t, habitual, pizzeria.demandaDe(Turno{dia: Jueves, franja: FranjaNoche}))
		assert.Equal(t, habitual, pizzeria.demandaDe(Turno{dia: Sabado, franja: FranjaManana}))
	})
}

func TestSinPuestosNoHayAlta(t *testing.T) {
	convey.Convey("A quien no sabe ocupar ningún puesto no se le da de alta", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1})

		err := pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, nil)

		assert.Equal[error](t, &TrabajadorInvalidoError{Nombre: "Daniel Pérez Ruiz", Motivo: MotivoSinPuestos}, err)
		assert.Zero(t, pizzeria.trabajadores)
	})
}

func TestSinTurnosDeContratoNoHayAlta(t *testing.T) {
	convey.Convey("A quien no tiene turnos de contrato no se le da de alta", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1})

		err := pizzeria.DaDeAlta("Daniel Pérez Ruiz", 0, []Puesto{PuestoCocinero})

		assert.Equal[error](t, &TrabajadorInvalidoError{Nombre: "Daniel Pérez Ruiz", Motivo: MotivoSinTurnosContrato}, err)
		assert.Zero(t, pizzeria.trabajadores)
	})
}

func TestNadieEntraDosVeces(t *testing.T) {
	convey.Convey("A la misma persona no se le da de alta dos veces, tampoco como extra", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		assert.IsError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 3, []Puesto{PuestoRepartidor}), ErrTrabajadorRepetido)
		assert.IsError(t, pizzeria.DaDeAltaExtra("Daniel Pérez Ruiz", 3, []Puesto{PuestoCocinero}), ErrTrabajadorRepetido)
		assert.Equal(t, 1, len(pizzeria.trabajadores))
	})
}

func TestMismoNombreYDistintosApellidos(t *testing.T) {
	convey.Convey("Dos personas con el mismo nombre y distintos apellidos sí caben", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1})

		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Gómez Vega", 3, []Puesto{PuestoRepartidor}))

		assert.Equal(t, 2, len(pizzeria.trabajadores))
	})
}

func pizzeriaQueNecesita(t *testing.T, demanda Demanda) *Pizzeria {
	t.Helper()
	pizzeria, err := NewPizzeria(demanda, demanda)
	assert.NoError(t, err)
	return pizzeria
}

func TestEnCadaPuestoQuienSabeOcuparlo(t *testing.T) {
	convey.Convey("En el horno pone a quien sabe ocuparlo", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 5, []Puesto{PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Yeni Castro Mora": PuestoHorno}, cuadrante[Turno{dia: Lunes, franja: FranjaManana}])
	})
}

func TestNoSobraGente(t *testing.T) {
	convey.Convey("No pone a más gente de la que hace falta", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 5, []Puesto{PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, 1, len(cuadrante[Turno{dia: Lunes, franja: FranjaManana}]))
	})
}

func TestNadieOcupaDosPuestos(t *testing.T) {
	convey.Convey("Nadie ocupa dos puestos en el mismo turno", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1, PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoCocinero, PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Sara Vega Luna": PuestoCocinero}, cuadrante[Turno{dia: Lunes, franja: FranjaManana}])
	})
}

func TestSaraAlHornoYDaniACocina(t *testing.T) {
	convey.Convey("Si Sara sabe cocina y horno y Dani solo cocina, Sara va al horno", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1, PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoCocinero, PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t,
			map[string]Puesto{"Sara Vega Luna": PuestoHorno, "Daniel Pérez Ruiz": PuestoCocinero},
			cuadrante[Turno{dia: Lunes, franja: FranjaManana}])
	})
}

func TestLosExtrasSoloTrabajanNochesDeFinDeSemana(t *testing.T) {
	convey.Convey("A un extra lo pone el viernes por la noche, pero no el lunes por la mañana", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoRepartidor: 1})
		assert.NoError(t, pizzeria.DaDeAltaExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Lucía Moreno Gil": PuestoRepartidor}, cuadrante[Turno{dia: Viernes, franja: FranjaNoche}])
		assert.Equal(t, map[string]Puesto{}, cuadrante[Turno{dia: Lunes, franja: FranjaManana}])
	})
}

func TestQuienFaltaUnTurnoPuedeVenirAlSiguiente(t *testing.T) {
	convey.Convey("Quien falta el lunes por la mañana solo falta ese turno", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{"Daniel Pérez Ruiz": {{dia: Lunes, franja: FranjaManana}}})

		assert.Equal(t, map[string]Puesto{}, cuadrante[Turno{dia: Lunes, franja: FranjaManana}])
		assert.Equal(t, map[string]Puesto{"Daniel Pérez Ruiz": PuestoCocinero}, cuadrante[Turno{dia: Lunes, franja: FranjaNoche}])
	})
}

func TestPuestosSinCubrir(t *testing.T) {
	convey.Convey("Dice qué puesto, en qué turno y cuánta gente falta", t, func() {
		domingoNoche := Turno{dia: Domingo, franja: FranjaNoche}
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoTelefono: 2})
		assert.NoError(t, pizzeria.DaDeAlta("Belén Ramos Soto", 5, []Puesto{PuestoTelefono}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoTelefono}))

		_, sinCubrir, _ := pizzeria.Cuadrar(Ausencias{"Sara Vega Luna": {domingoNoche}})

		assert.Equal(t, []PuestoSinCubrir{{turno: domingoNoche, puesto: PuestoTelefono, faltan: 1}}, sinCubrir)
	})
}

func TestPrimeroQuienMasTurnosDebe(t *testing.T) {
	convey.Convey("Da el turno a quien más le falta para llegar a su contrato", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoHorno: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 4, []Puesto{PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 5, []Puesto{PuestoHorno}))

		cuadrante, _, _ := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]Puesto{"Sara Vega Luna": PuestoHorno}, cuadrante[Turno{dia: Lunes, franja: FranjaManana}])
		assert.Equal(t, map[string]Puesto{"Yeni Castro Mora": PuestoHorno}, cuadrante[Turno{dia: Lunes, franja: FranjaNoche}])
	})
}

func TestQuienTieneTurnosDeSobraDejaUnoAQuienLeFalta(t *testing.T) {
	convey.Convey("Si a Sara le sobra un turno y a Dani le falta, Dani releva a Sara", t, func() {
		pizzeria, err := NewPizzeria(Demanda{PuestoCocinero: 1}, Demanda{PuestoHorno: 1})
		assert.NoError(t, err)
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 3, []Puesto{PuestoCocinero, PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 9, []Puesto{PuestoCocinero}))

		_, _, porDebajo := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]int{}, porDebajo)
	})
}

func TestElRelevoPuedePasarPorOtraPersona(t *testing.T) {
	convey.Convey("Dani releva a Sara en cocina y Sara releva a Yeni en el horno", t, func() {
		pizzeria, err := NewPizzeria(Demanda{PuestoCocinero: 1}, Demanda{PuestoHorno: 1})
		assert.NoError(t, err)
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 2, []Puesto{PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 6, []Puesto{PuestoCocinero, PuestoHorno}))
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 4, []Puesto{PuestoCocinero}))

		_, _, porDebajo := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]int{}, porDebajo)
	})
}

func TestSinTurnosParaTodosFaltaLoMinimo(t *testing.T) {
	convey.Convey("Con 25 turnos de contrato y 24 plazas, solo falta uno", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoCocinero: 2})
		assert.NoError(t, pizzeria.DaDeAlta("Sara Vega Luna", 9, []Puesto{PuestoCocinero}))
		assert.NoError(t, pizzeria.DaDeAlta("Yeni Castro Mora", 8, []Puesto{PuestoCocinero}))
		assert.NoError(t, pizzeria.DaDeAlta("Daniel Pérez Ruiz", 8, []Puesto{PuestoCocinero}))

		_, _, porDebajo := pizzeria.Cuadrar(Ausencias{})

		assert.Equal(t, map[string]int{"Daniel Pérez Ruiz": 1}, porDebajo)
	})
}

func TestQuienNoLlegaASuContrato(t *testing.T) {
	convey.Convey("Dice quién no llega a su contrato y cuántos turnos le faltan", t, func() {
		pizzeria := pizzeriaQueNecesita(t, Demanda{PuestoRepartidor: 1})
		assert.NoError(t, pizzeria.DaDeAlta("Salvador Ortiz León", 5, []Puesto{PuestoRepartidor}))
		assert.NoError(t, pizzeria.DaDeAltaExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor}))

		_, _, porDebajo := pizzeria.Cuadrar(Ausencias{"Lucía Moreno Gil": {{dia: Viernes, franja: FranjaNoche}}})

		assert.Equal(t, map[string]int{"Lucía Moreno Gil": 1}, porDebajo)
	})
}
