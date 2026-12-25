package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func nuevoTrabajador(t *testing.T, nombre string, turnosDeContrato uint, habilidades []Puesto) *Trabajador {
	t.Helper()
	trabajador, err := NewTrabajador(nombre, turnosDeContrato, habilidades)
	assert.NoError(t, err)
	return trabajador
}

func TestPuestosSinCubrir(t *testing.T) {
	belen := nuevoTrabajador(t, "Belén", 20, []Puesto{PuestoTelefono})
	salva := nuevoTrabajador(t, "Salva", 20, []Puesto{PuestoRepartidor})
	ruben := nuevoTrabajador(t, "Rubén", 20, []Puesto{PuestoRepartidor})

	t.Run("el fin de semana hacen falta dos personas al teléfono y solo está Belén", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(Sabado, FranjaNoche, PuestoTelefono, 2)
		cuadrante.Asigna(Sabado, FranjaNoche, belen, PuestoTelefono)

		assert.Equal(t,
			[]PuestoSinCubrir{{turno: Turno{dia: Sabado, franja: FranjaNoche}, puesto: PuestoTelefono, faltan: 1}},
			cuadrante.PuestosSinCubrir())
	})

	t.Run("más personas de las necesarias no es un puesto sin cubrir", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(Sabado, FranjaNoche, PuestoRepartidor, 1)
		cuadrante.Asigna(Sabado, FranjaNoche, salva, PuestoRepartidor)
		cuadrante.Asigna(Sabado, FranjaNoche, ruben, PuestoRepartidor)

		assert.Zero(t, cuadrante.PuestosSinCubrir())
	})

	t.Run("los huecos salen en el orden de los turnos y de los puestos", func(t *testing.T) {
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(Domingo, FranjaManana, PuestoRepartidor, 1)
		cuadrante.Necesita(Lunes, FranjaNoche, PuestoTelefono, 1)
		cuadrante.Necesita(Lunes, FranjaManana, PuestoHorno, 1)
		cuadrante.Necesita(Lunes, FranjaManana, PuestoCocinero, 2)

		assert.Equal(t,
			[]PuestoSinCubrir{
				{turno: Turno{dia: Lunes, franja: FranjaManana}, puesto: PuestoCocinero, faltan: 2},
				{turno: Turno{dia: Lunes, franja: FranjaManana}, puesto: PuestoHorno, faltan: 1},
				{turno: Turno{dia: Lunes, franja: FranjaNoche}, puesto: PuestoTelefono, faltan: 1},
				{turno: Turno{dia: Domingo, franja: FranjaManana}, puesto: PuestoRepartidor, faltan: 1},
			},
			cuadrante.PuestosSinCubrir())
	})
}

func TestCuadrar(t *testing.T) {
	lunesManana := Turno{dia: Lunes, franja: FranjaManana}
	miercolesManana := Turno{dia: Miercoles, franja: FranjaManana}
	sabadoNoche := Turno{dia: Sabado, franja: FranjaNoche}

	t.Run("pone en cada plaza a alguien que sabe ocupar el puesto", func(t *testing.T) {
		salva := nuevoTrabajador(t, "Salva", 20, []Puesto{PuestoRepartidor})
		yeni := nuevoTrabajador(t, "Yeni", 20, []Puesto{PuestoHorno})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(Sabado, FranjaNoche, PuestoHorno, 1)

		cuadrante.Cuadrar([]*Trabajador{salva, yeni})

		assert.Equal(t, map[*Trabajador]Puesto{yeni: PuestoHorno}, cuadrante.asignaciones[sabadoNoche])
	})

	t.Run("entre quienes pueden, elige al que menos turnos lleva", func(t *testing.T) {
		belen := nuevoTrabajador(t, "Belén", 20, []Puesto{PuestoTelefono})
		sara := nuevoTrabajador(t, "Sara", 20, []Puesto{PuestoTelefono})
		cuadrante := NewCuadranteSemanal()
		cuadrante.Necesita(Lunes, FranjaManana, PuestoTelefono, 1)
		cuadrante.Necesita(Miercoles, FranjaManana, PuestoTelefono, 1)

		cuadrante.Cuadrar([]*Trabajador{sara, belen})

		assert.Equal(t, map[*Trabajador]Puesto{belen: PuestoTelefono}, cuadrante.asignaciones[lunesManana])
		assert.Equal(t, map[*Trabajador]Puesto{sara: PuestoTelefono}, cuadrante.asignaciones[miercolesManana])
	})
}
