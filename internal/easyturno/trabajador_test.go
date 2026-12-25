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
		_, err := NewTrabajador("Lucía", 20, []Puesto{PuestoHorno})

		assert.NoError(t, err)
	})

	t.Run("guarda los puestos que sabe ocupar", func(t *testing.T) {
		lucia, err := NewTrabajador("Lucía", 20, []Puesto{PuestoHorno, PuestoTelefono})

		assert.NoError(t, err)
		assert.Equal(t, map[Puesto]struct{}{PuestoHorno: {}, PuestoTelefono: {}}, lucia.habilidades)
	})
}
