package easyturno

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestNewTrabajador(t *testing.T) {
	t.Run("sin turnos de contrato no se puede crear", func(t *testing.T) {
		_, err := NewTrabajador("Pedro", 0, []Puesto{PuestoRepartidor})

		assert.Equal[error](t, &TrabajadorInvalidoError{Nombre: "Pedro", Motivo: MotivoSinTurnosContrato}, err)
	})

	t.Run("sin ningún puesto que sepa ocupar no se puede crear", func(t *testing.T) {
		_, err := NewTrabajador("Pedro", 5, nil)

		assert.Equal[error](t, &TrabajadorInvalidoError{Nombre: "Pedro", Motivo: MotivoSinPuestos}, err)
	})

	t.Run("el mensaje de error dice qué trabajador es y por qué no se puede crear", func(t *testing.T) {
		_, err := NewTrabajador("Pedro", 0, []Puesto{PuestoRepartidor})

		assert.EqualError(t, err, "Pedro no tiene turnos de contrato")
	})

	t.Run("con turnos de contrato y al menos un puesto se crea sin error", func(t *testing.T) {
		_, err := NewTrabajador("Lucía", 5, []Puesto{PuestoHorno})

		assert.NoError(t, err)
	})

	t.Run("guarda los puestos que sabe ocupar", func(t *testing.T) {
		lucia, err := NewTrabajador("Lucía", 5, []Puesto{PuestoHorno, PuestoTelefono})

		assert.NoError(t, err)
		assert.Equal(t, map[Puesto]struct{}{PuestoHorno: {}, PuestoTelefono: {}}, lucia.habilidades)
	})
}

func TestPuedeTrabajar(t *testing.T) {
	viernesNoche := Turno{dia: Viernes, franja: FranjaNoche}
	sabadoManana := Turno{dia: Sabado, franja: FranjaManana}

	t.Run("un extra puede trabajar el viernes por la noche", func(t *testing.T) {
		extra, err := NewExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor})

		assert.NoError(t, err)
		assert.True(t, extra.puedeTrabajar(viernesNoche))
	})

	t.Run("un extra no puede trabajar el sábado por la mañana", func(t *testing.T) {
		extra, err := NewExtra("Lucía Moreno Gil", 3, []Puesto{PuestoRepartidor})

		assert.NoError(t, err)
		assert.False(t, extra.puedeTrabajar(sabadoManana))
	})

	t.Run("quien no es extra puede trabajar el sábado por la mañana", func(t *testing.T) {
		daniel, err := NewTrabajador("Daniel Pérez Ruiz", 5, []Puesto{PuestoCocinero})

		assert.NoError(t, err)
		assert.True(t, daniel.puedeTrabajar(sabadoManana))
	})
}
