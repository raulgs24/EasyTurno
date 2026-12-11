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
	lunesDia := Turno{dia: time.Monday, franja: FranjaDia}
	lunesNoche := Turno{dia: time.Monday, franja: FranjaNoche}
	sabadoNoche := Turno{dia: time.Saturday, franja: FranjaNoche}
	domingoDia := Turno{dia: time.Sunday, franja: FranjaDia}

	t.Run("el fin de semana hacen falta dos personas al teléfono y solo está Belén", func(t *testing.T) {
		demanda := Demanda{plazas: map[Turno]map[Puesto]uint{sabadoNoche: {PuestoTelefono: 2}}}
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{sabadoNoche: {belen: PuestoTelefono}}}

		assert.Equal(t,
			[]PuestoSinCubrir{{turno: sabadoNoche, puesto: PuestoTelefono, faltan: 1}},
			cuadrante.PuestosSinCubrir(demanda))
	})

	t.Run("más personas de las necesarias no es un puesto sin cubrir", func(t *testing.T) {
		demanda := Demanda{plazas: map[Turno]map[Puesto]uint{sabadoNoche: {PuestoRepartidor: 1}}}
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			sabadoNoche: {salva: PuestoRepartidor, ruben: PuestoRepartidor},
		}}

		assert.Zero(t, cuadrante.PuestosSinCubrir(demanda))
	})

	t.Run("los huecos salen en el orden de los turnos y de los puestos", func(t *testing.T) {
		demanda := Demanda{plazas: map[Turno]map[Puesto]uint{
			domingoDia: {PuestoRepartidor: 1},
			lunesNoche: {PuestoTelefono: 1},
			lunesDia:   {PuestoHorno: 1, PuestoCocinero: 2},
		}}

		assert.Equal(t,
			[]PuestoSinCubrir{
				{turno: lunesDia, puesto: PuestoCocinero, faltan: 2},
				{turno: lunesDia, puesto: PuestoHorno, faltan: 1},
				{turno: lunesNoche, puesto: PuestoTelefono, faltan: 1},
				{turno: domingoDia, puesto: PuestoRepartidor, faltan: 1},
			},
			Cuadrante{}.PuestosSinCubrir(demanda))
	})
}

func TestPuestosSinHabilidad(t *testing.T) {
	sara := nuevoTrabajador(t, "Sara", 20, []Puesto{PuestoCocinero, PuestoHorno, PuestoTelefono})
	salva := nuevoTrabajador(t, "Salva", 20, []Puesto{PuestoRepartidor})
	viernesNoche := Turno{dia: time.Friday, franja: FranjaNoche}
	sabadoDia := Turno{dia: time.Saturday, franja: FranjaDia}

	t.Run("Sara sabe ocupar varios puestos y puede estar en cualquiera", func(t *testing.T) {
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			viernesNoche: {sara: PuestoTelefono},
			sabadoDia:    {sara: PuestoHorno},
		}}

		assert.Zero(t, cuadrante.PuestosSinHabilidad())
	})

	t.Run("los fallos salen en el orden de los turnos y, en cada turno, por nombre", func(t *testing.T) {
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			sabadoDia:    {sara: PuestoRepartidor, salva: PuestoTelefono},
			viernesNoche: {salva: PuestoCocinero},
		}}

		assert.Equal(t,
			[]PuestoSinHabilidad{
				{turno: viernesNoche, trabajador: salva, puesto: PuestoCocinero},
				{turno: sabadoDia, trabajador: salva, puesto: PuestoTelefono},
				{turno: sabadoDia, trabajador: sara, puesto: PuestoRepartidor},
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
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{lunesNoche: {daniel: PuestoCocinero}}}

		assert.Zero(t, cuadrante.TrabajadoresNoDisponibles())
	})

	t.Run("si no puede en todo el lunes falla de día y de noche", func(t *testing.T) {
		daniel := nuevoTrabajador(t, "Daniel", 20, []Puesto{PuestoCocinero}, lunesDia, lunesNoche)
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			lunesNoche: {daniel: PuestoCocinero},
			lunesDia:   {daniel: PuestoCocinero, yeni: PuestoHorno},
		}}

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
	lunesDia := Turno{dia: time.Monday, franja: FranjaDia}
	viernesDia := Turno{dia: time.Friday, franja: FranjaDia}
	viernesNoche := Turno{dia: time.Friday, franja: FranjaNoche}
	sabadoDia := Turno{dia: time.Saturday, franja: FranjaDia}
	sabadoNoche := Turno{dia: time.Saturday, franja: FranjaNoche}
	domingoNoche := Turno{dia: time.Sunday, franja: FranjaNoche}

	t.Run("de noche el viernes y de día el sábado se queda sin descanso", func(t *testing.T) {
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			viernesNoche: {dani: PuestoCocinero},
			sabadoDia:    {dani: PuestoCocinero},
		}}

		assert.Equal(t,
			[]TrabajadorSinDescanso{{trabajador: dani, noche: viernesNoche, diaSiguiente: sabadoDia}},
			cuadrante.TrabajadoresSinDescanso())
	})

	t.Run("el turno de día y el de noche del mismo día no es falta de descanso", func(t *testing.T) {
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			viernesDia:   {dani: PuestoCocinero},
			viernesNoche: {dani: PuestoCocinero},
		}}

		assert.Zero(t, cuadrante.TrabajadoresSinDescanso())
	})

	t.Run("de noche dos días seguidos no es falta de descanso", func(t *testing.T) {
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			viernesNoche: {dani: PuestoCocinero},
			sabadoNoche:  {dani: PuestoCocinero},
		}}

		assert.Zero(t, cuadrante.TrabajadoresSinDescanso())
	})

	t.Run("la noche del domingo no se compara con el lunes de la misma semana", func(t *testing.T) {
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			domingoNoche: {dani: PuestoCocinero},
			lunesDia:     {dani: PuestoCocinero},
		}}

		assert.Zero(t, cuadrante.TrabajadoresSinDescanso())
	})
}

func TestTrabajadoresConExcesoDeHoras(t *testing.T) {
	lunesDia := Turno{dia: time.Monday, franja: FranjaDia}
	lunesNoche := Turno{dia: time.Monday, franja: FranjaNoche}
	martesDia := Turno{dia: time.Tuesday, franja: FranjaDia}

	t.Run("con exactamente sus horas de contrato no hay fallo", func(t *testing.T) {
		nerea := nuevoTrabajador(t, "Nerea", 2*horasPorTurno, []Puesto{PuestoCocinero})
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			lunesDia:  {nerea: PuestoCocinero},
			martesDia: {nerea: PuestoCocinero},
		}}

		assert.Zero(t, cuadrante.TrabajadoresConExcesoDeHoras())
	})

	t.Run("el turno de día y el de noche del mismo día cuentan como dos turnos", func(t *testing.T) {
		nerea := nuevoTrabajador(t, "Nerea", horasPorTurno, []Puesto{PuestoHorno})
		dani := nuevoTrabajador(t, "Dani", horasPorTurno, []Puesto{PuestoCocinero})
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			lunesDia:   {nerea: PuestoHorno, dani: PuestoCocinero},
			lunesNoche: {nerea: PuestoHorno, dani: PuestoCocinero},
		}}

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
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{
			lunesDia:  {nerea: PuestoCocinero, dani: PuestoCocinero},
			martesDia: {nerea: PuestoCocinero, dani: PuestoCocinero},
		}}

		assert.Equal(t,
			[]TrabajadorConExcesoDeHoras{{trabajador: dani, horasAsignadas: 2 * horasPorTurno, horasContrato: horasPorTurno}},
			cuadrante.TrabajadoresConExcesoDeHoras())
	})
}

func TestRevisar(t *testing.T) {
	lunesDia := Turno{dia: time.Monday, franja: FranjaDia}
	sabadoNoche := Turno{dia: time.Saturday, franja: FranjaNoche}

	t.Run("un cuadrante correcto no tiene fallos", func(t *testing.T) {
		yeni := nuevoTrabajador(t, "Yeni", horasPorTurno, []Puesto{PuestoHorno})
		demanda := Demanda{plazas: map[Turno]map[Puesto]uint{sabadoNoche: {PuestoHorno: 1}}}
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{sabadoNoche: {yeni: PuestoHorno}}}

		assert.Zero(t, cuadrante.Revisar(demanda))
	})

	t.Run("aparecen todos los fallos juntos y no solo el primero", func(t *testing.T) {
		daniel := nuevoTrabajador(t, "Daniel", horasPorTurno, []Puesto{PuestoCocinero}, lunesDia)
		demanda := Demanda{plazas: map[Turno]map[Puesto]uint{
			lunesDia:    {PuestoCocinero: 1},
			sabadoNoche: {PuestoHorno: 1},
		}}
		cuadrante := Cuadrante{asignaciones: map[Turno]map[*Trabajador]Puesto{lunesDia: {daniel: PuestoCocinero}}}

		assert.Equal(t,
			[]Fallo{
				PuestoSinCubrir{turno: sabadoNoche, puesto: PuestoHorno, faltan: 1},
				TrabajadorNoDisponible{turno: lunesDia, trabajador: daniel, puesto: PuestoCocinero},
			},
			cuadrante.Revisar(demanda))
	})
}
