package easyturno

import (
	"testing"
	"time"

	"github.com/alecthomas/assert/v2"
)

func nuevoTrabajador(t *testing.T, nombre string, horas uint, habilidades []Puesto, indisponibilidad ...Turno) *Trabajador {
	t.Helper()
	trabajador, err := NewTrabajador(nombre, horas, habilidades, indisponibilidad)
	assert.NoError(t, err)
	return trabajador
}

func TestPuestosSinCubrir(t *testing.T) {
	belen := nuevoTrabajador(t, "Belén", 20, []Puesto{PuestoTelefono})
	salva := nuevoTrabajador(t, "Salva", 20, []Puesto{PuestoRepartidor})
	ruben := nuevoTrabajador(t, "Rubén", 20, []Puesto{PuestoRepartidor})

	t.Run("el fin de semana hacen falta dos personas al teléfono y solo está Belén", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Saturday, FranjaNoche, PuestoTelefono, 2)
		cuadrante.Asigna(time.Saturday, FranjaNoche, belen, PuestoTelefono)

		assert.Equal(t,
			[]PuestoSinCubrir{{turno: Turno{dia: time.Saturday, franja: FranjaNoche}, puesto: PuestoTelefono, faltan: 1}},
			cuadrante.PuestosSinCubrir())
	})

	t.Run("más personas de las necesarias no es un puesto sin cubrir", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Saturday, FranjaNoche, PuestoRepartidor, 1)
		cuadrante.Asigna(time.Saturday, FranjaNoche, salva, PuestoRepartidor)
		cuadrante.Asigna(time.Saturday, FranjaNoche, ruben, PuestoRepartidor)

		assert.Zero(t, cuadrante.PuestosSinCubrir())
	})

	t.Run("los huecos salen en el orden de los turnos y de los puestos", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Sunday, FranjaDia, PuestoRepartidor, 1)
		cuadrante.Necesita(time.Monday, FranjaNoche, PuestoTelefono, 1)
		cuadrante.Necesita(time.Monday, FranjaDia, PuestoHorno, 1)
		cuadrante.Necesita(time.Monday, FranjaDia, PuestoCocinero, 2)

		assert.Equal(t,
			[]PuestoSinCubrir{
				{turno: Turno{dia: time.Monday, franja: FranjaDia}, puesto: PuestoCocinero, faltan: 2},
				{turno: Turno{dia: time.Monday, franja: FranjaDia}, puesto: PuestoHorno, faltan: 1},
				{turno: Turno{dia: time.Monday, franja: FranjaNoche}, puesto: PuestoTelefono, faltan: 1},
				{turno: Turno{dia: time.Sunday, franja: FranjaDia}, puesto: PuestoRepartidor, faltan: 1},
			},
			cuadrante.PuestosSinCubrir())
	})
}

func TestPuestosSinHabilidad(t *testing.T) {
	sara := nuevoTrabajador(t, "Sara", 20, []Puesto{PuestoCocinero, PuestoHorno, PuestoTelefono})
	salva := nuevoTrabajador(t, "Salva", 20, []Puesto{PuestoRepartidor})

	t.Run("Sara sabe ocupar varios puestos y puede estar en cualquiera", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Friday, FranjaNoche, sara, PuestoTelefono)
		cuadrante.Asigna(time.Saturday, FranjaDia, sara, PuestoHorno)

		assert.Zero(t, cuadrante.PuestosSinHabilidad())
	})

	t.Run("los fallos salen en el orden de los turnos y, en cada turno, por nombre", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Saturday, FranjaDia, sara, PuestoRepartidor)
		cuadrante.Asigna(time.Saturday, FranjaDia, salva, PuestoTelefono)
		cuadrante.Asigna(time.Friday, FranjaNoche, salva, PuestoCocinero)

		assert.Equal(t,
			[]PuestoSinHabilidad{
				{turno: Turno{dia: time.Friday, franja: FranjaNoche}, trabajador: salva, puesto: PuestoCocinero},
				{turno: Turno{dia: time.Saturday, franja: FranjaDia}, trabajador: salva, puesto: PuestoTelefono},
				{turno: Turno{dia: time.Saturday, franja: FranjaDia}, trabajador: sara, puesto: PuestoRepartidor},
			},
			cuadrante.PuestosSinHabilidad())
	})
}

func TestTrabajadoresNoDisponibles(t *testing.T) {
	lunesDia := Turno{dia: time.Monday, franja: FranjaDia}
	lunesNoche := Turno{dia: time.Monday, franja: FranjaNoche}
	yeni := nuevoTrabajador(t, "Yeni", 20, []Puesto{PuestoHorno})

	t.Run("tener clase el lunes de día no le impide trabajar el lunes por la noche", func(t *testing.T) {
		daniel := nuevoTrabajador(t, "Daniel", 20, []Puesto{PuestoCocinero}, lunesDia)
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Monday, FranjaNoche, daniel, PuestoCocinero)

		assert.Zero(t, cuadrante.TrabajadoresNoDisponibles())
	})

	t.Run("si no puede en todo el lunes falla de día y de noche", func(t *testing.T) {
		daniel := nuevoTrabajador(t, "Daniel", 20, []Puesto{PuestoCocinero}, lunesDia, lunesNoche)
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Monday, FranjaNoche, daniel, PuestoCocinero)
		cuadrante.Asigna(time.Monday, FranjaDia, daniel, PuestoCocinero)
		cuadrante.Asigna(time.Monday, FranjaDia, yeni, PuestoHorno)

		assert.Equal(t,
			[]TrabajadorNoDisponible{
				{turno: lunesDia, trabajador: daniel, puesto: PuestoCocinero},
				{turno: lunesNoche, trabajador: daniel, puesto: PuestoCocinero},
			},
			cuadrante.TrabajadoresNoDisponibles())
	})
}

func TestTrabajadoresSinDescanso(t *testing.T) {
	dani := nuevoTrabajador(t, "Dani", 20, []Puesto{PuestoCocinero})

	t.Run("de noche el viernes y de día el sábado se queda sin descanso", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Friday, FranjaNoche, dani, PuestoCocinero)
		cuadrante.Asigna(time.Saturday, FranjaDia, dani, PuestoCocinero)

		assert.Equal(t,
			[]TrabajadorSinDescanso{{
				trabajador:   dani,
				noche:        Turno{dia: time.Friday, franja: FranjaNoche},
				diaSiguiente: Turno{dia: time.Saturday, franja: FranjaDia},
			}},
			cuadrante.TrabajadoresSinDescanso())
	})

	t.Run("el turno de día y el de noche del mismo día no es falta de descanso", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Friday, FranjaDia, dani, PuestoCocinero)
		cuadrante.Asigna(time.Friday, FranjaNoche, dani, PuestoCocinero)

		assert.Zero(t, cuadrante.TrabajadoresSinDescanso())
	})

	t.Run("de noche dos días seguidos no es falta de descanso", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Friday, FranjaNoche, dani, PuestoCocinero)
		cuadrante.Asigna(time.Saturday, FranjaNoche, dani, PuestoCocinero)

		assert.Zero(t, cuadrante.TrabajadoresSinDescanso())
	})

	t.Run("la noche del domingo no se compara con el lunes de la misma semana", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Sunday, FranjaNoche, dani, PuestoCocinero)
		cuadrante.Asigna(time.Monday, FranjaDia, dani, PuestoCocinero)

		assert.Zero(t, cuadrante.TrabajadoresSinDescanso())
	})
}

func TestTrabajadoresConExcesoDeHoras(t *testing.T) {
	t.Run("con exactamente sus horas de contrato no hay fallo", func(t *testing.T) {
		nerea := nuevoTrabajador(t, "Nerea", 2*horasPorTurno, []Puesto{PuestoCocinero})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Monday, FranjaDia, nerea, PuestoCocinero)
		cuadrante.Asigna(time.Tuesday, FranjaDia, nerea, PuestoCocinero)

		assert.Zero(t, cuadrante.TrabajadoresConExcesoDeHoras())
	})

	t.Run("el turno de día y el de noche del mismo día cuentan como dos turnos", func(t *testing.T) {
		nerea := nuevoTrabajador(t, "Nerea", horasPorTurno, []Puesto{PuestoHorno})
		dani := nuevoTrabajador(t, "Dani", horasPorTurno, []Puesto{PuestoCocinero})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Monday, FranjaDia, nerea, PuestoHorno)
		cuadrante.Asigna(time.Monday, FranjaNoche, nerea, PuestoHorno)
		cuadrante.Asigna(time.Monday, FranjaDia, dani, PuestoCocinero)
		cuadrante.Asigna(time.Monday, FranjaNoche, dani, PuestoCocinero)

		assert.Equal(t,
			[]TrabajadorConExcesoDeHoras{
				{trabajador: dani, horasAsignadas: 2 * horasPorTurno, horasContrato: horasPorTurno},
				{trabajador: nerea, horasAsignadas: 2 * horasPorTurno, horasContrato: horasPorTurno},
			},
			cuadrante.TrabajadoresConExcesoDeHoras())
	})

	t.Run("si Dani se pasa y Nerea no, solo aparece Dani", func(t *testing.T) {
		nerea := nuevoTrabajador(t, "Nerea", 2*horasPorTurno, []Puesto{PuestoCocinero})
		dani := nuevoTrabajador(t, "Dani", horasPorTurno, []Puesto{PuestoCocinero})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Asigna(time.Monday, FranjaDia, nerea, PuestoCocinero)
		cuadrante.Asigna(time.Tuesday, FranjaDia, nerea, PuestoCocinero)
		cuadrante.Asigna(time.Monday, FranjaDia, dani, PuestoCocinero)
		cuadrante.Asigna(time.Tuesday, FranjaDia, dani, PuestoCocinero)

		assert.Equal(t,
			[]TrabajadorConExcesoDeHoras{{trabajador: dani, horasAsignadas: 2 * horasPorTurno, horasContrato: horasPorTurno}},
			cuadrante.TrabajadoresConExcesoDeHoras())
	})
}

func TestRevisar(t *testing.T) {
	t.Run("un cuadrante correcto no tiene fallos", func(t *testing.T) {
		yeni := nuevoTrabajador(t, "Yeni", horasPorTurno, []Puesto{PuestoHorno})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Saturday, FranjaNoche, PuestoHorno, 1)
		cuadrante.Asigna(time.Saturday, FranjaNoche, yeni, PuestoHorno)

		assert.Zero(t, cuadrante.Revisar())
	})

	t.Run("aparecen todos los fallos juntos y no solo el primero", func(t *testing.T) {
		lunesDia := Turno{dia: time.Monday, franja: FranjaDia}
		daniel := nuevoTrabajador(t, "Daniel", horasPorTurno, []Puesto{PuestoCocinero}, lunesDia)
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Monday, FranjaDia, PuestoCocinero, 1)
		cuadrante.Necesita(time.Saturday, FranjaNoche, PuestoHorno, 1)
		cuadrante.Asigna(time.Monday, FranjaDia, daniel, PuestoCocinero)

		assert.Equal(t,
			[]Fallo{
				PuestoSinCubrir{turno: Turno{dia: time.Saturday, franja: FranjaNoche}, puesto: PuestoHorno, faltan: 1},
				TrabajadorNoDisponible{turno: lunesDia, trabajador: daniel, puesto: PuestoCocinero},
			},
			cuadrante.Revisar())
	})
}

func TestCuadrar(t *testing.T) {
	lunesDia := Turno{dia: time.Monday, franja: FranjaDia}
	martesDia := Turno{dia: time.Tuesday, franja: FranjaDia}
	sabadoDia := Turno{dia: time.Saturday, franja: FranjaDia}
	sabadoNoche := Turno{dia: time.Saturday, franja: FranjaNoche}

	t.Run("pone en cada plaza a alguien que sabe ocupar el puesto", func(t *testing.T) {
		salva := nuevoTrabajador(t, "Salva", 20, []Puesto{PuestoRepartidor})
		yeni := nuevoTrabajador(t, "Yeni", 20, []Puesto{PuestoHorno})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Saturday, FranjaNoche, PuestoHorno, 1)

		cuadrante.Cuadrar([]*Trabajador{salva, yeni})

		assert.Equal(t, map[*Trabajador]Puesto{yeni: PuestoHorno}, cuadrante.asignaciones[sabadoNoche])
	})

	t.Run("no pone a quien no está disponible en ese turno", func(t *testing.T) {
		daniel := nuevoTrabajador(t, "Daniel", 20, []Puesto{PuestoCocinero}, lunesDia)
		dani := nuevoTrabajador(t, "Dani", 20, []Puesto{PuestoCocinero})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Monday, FranjaDia, PuestoCocinero, 1)

		cuadrante.Cuadrar([]*Trabajador{daniel, dani})

		assert.Equal(t, map[*Trabajador]Puesto{dani: PuestoCocinero}, cuadrante.asignaciones[lunesDia])
	})

	t.Run("si el único cocinero trabaja el viernes de noche, el sábado de día queda sin cubrir", func(t *testing.T) {
		dani := nuevoTrabajador(t, "Dani", 20, []Puesto{PuestoCocinero})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Friday, FranjaNoche, PuestoCocinero, 1)
		cuadrante.Necesita(time.Saturday, FranjaDia, PuestoCocinero, 1)

		cuadrante.Cuadrar([]*Trabajador{dani})

		assert.Equal(t,
			[]PuestoSinCubrir{{turno: sabadoDia, puesto: PuestoCocinero, faltan: 1}},
			cuadrante.PuestosSinCubrir())
	})

	t.Run("no pone a nadie por encima de sus horas de contrato", func(t *testing.T) {
		nerea := nuevoTrabajador(t, "Nerea", horasPorTurno, []Puesto{PuestoCocinero})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Monday, FranjaDia, PuestoCocinero, 1)
		cuadrante.Necesita(time.Tuesday, FranjaDia, PuestoCocinero, 1)

		cuadrante.Cuadrar([]*Trabajador{nerea})

		assert.Equal(t,
			[]PuestoSinCubrir{{turno: martesDia, puesto: PuestoCocinero, faltan: 1}},
			cuadrante.PuestosSinCubrir())
	})

	t.Run("entre quienes pueden, elige al que menos turnos lleva", func(t *testing.T) {
		belen := nuevoTrabajador(t, "Belén", 20, []Puesto{PuestoTelefono})
		sara := nuevoTrabajador(t, "Sara", 20, []Puesto{PuestoTelefono})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Monday, FranjaDia, PuestoTelefono, 1)
		cuadrante.Necesita(time.Tuesday, FranjaDia, PuestoTelefono, 1)

		cuadrante.Cuadrar([]*Trabajador{sara, belen})

		assert.Equal(t, map[*Trabajador]Puesto{belen: PuestoTelefono}, cuadrante.asignaciones[lunesDia])
		assert.Equal(t, map[*Trabajador]Puesto{sara: PuestoTelefono}, cuadrante.asignaciones[martesDia])
	})

	t.Run("el cuadrante que sale no incumple ninguna regla", func(t *testing.T) {
		belen := nuevoTrabajador(t, "Belén", 2*horasPorTurno, []Puesto{PuestoTelefono, PuestoHorno})
		sara := nuevoTrabajador(t, "Sara", 2*horasPorTurno, []Puesto{PuestoTelefono, PuestoHorno})
		yeni := nuevoTrabajador(t, "Yeni", 2*horasPorTurno, []Puesto{PuestoHorno}, sabadoNoche)

		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(time.Friday, FranjaNoche, PuestoHorno, 1)
		cuadrante.Necesita(time.Saturday, FranjaDia, PuestoHorno, 1)
		cuadrante.Necesita(time.Saturday, FranjaNoche, PuestoHorno, 1)
		cuadrante.Necesita(time.Saturday, FranjaNoche, PuestoTelefono, 1)

		cuadrante.Cuadrar([]*Trabajador{belen, sara, yeni})

		assert.Zero(t, cuadrante.Revisar())
	})

}
