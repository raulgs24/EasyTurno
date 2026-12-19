package easyturno

import (
	"cmp"
	"maps"
	"slices"
	"time"
)

type CuadranteSemanal struct {
	plazas       map[Turno]map[Puesto]uint
	asignaciones map[Turno]map[*Trabajador]Puesto
}

func NewCuadranteSemanal() *CuadranteSemanal {
	return &CuadranteSemanal{
		plazas:       make(map[Turno]map[Puesto]uint),
		asignaciones: make(map[Turno]map[*Trabajador]Puesto),
	}
}

func (c *CuadranteSemanal) Necesita(dia time.Weekday, franja Franja, puesto Puesto, personas uint) {
	turno := Turno{dia: dia, franja: franja}
	if c.plazas[turno] == nil {
		c.plazas[turno] = make(map[Puesto]uint)
	}
	c.plazas[turno][puesto] = personas
}

func (c *CuadranteSemanal) Asigna(dia time.Weekday, franja Franja, trabajador *Trabajador, puesto Puesto) {
	c.asignar(Turno{dia: dia, franja: franja}, trabajador, puesto)
}

func (c *CuadranteSemanal) asignar(turno Turno, trabajador *Trabajador, puesto Puesto) {
	if c.asignaciones[turno] == nil {
		c.asignaciones[turno] = make(map[*Trabajador]Puesto)
	}
	c.asignaciones[turno][trabajador] = puesto
}

func (c *CuadranteSemanal) Cuadrar(plantilla []*Trabajador) {
	for _, turno := range turnosDeLaSemana() {
		for _, puesto := range puestosDelLocal {
			c.cubrir(turno, puesto, plantilla)
		}
	}
}

func (c *CuadranteSemanal) cubrir(turno Turno, puesto Puesto, plantilla []*Trabajador) {
	for c.personasPorPuesto(turno)[puesto] < c.plazas[turno][puesto] {
		candidatos := slices.DeleteFunc(slices.Clone(plantilla), func(trabajador *Trabajador) bool {
			return !c.puedeOcupar(turno, puesto, trabajador)
		})
		if len(candidatos) == 0 {
			return
		}
		turnos := c.turnosPorTrabajador()
		elegido := slices.MinFunc(candidatos, func(a, b *Trabajador) int {
			return cmp.Or(cmp.Compare(turnos[a], turnos[b]), cmp.Compare(a.nombre, b.nombre))
		})
		c.asignar(turno, elegido, puesto)
	}
}

func (c *CuadranteSemanal) puedeOcupar(turno Turno, puesto Puesto, trabajador *Trabajador) bool {
	_, yaTrabaja := c.asignaciones[turno][trabajador]
	horas := (c.turnosPorTrabajador()[trabajador] + 1) * horasPorTurno
	return trabajador.sabeOcupar(puesto) &&
		trabajador.disponible(turno) &&
		!yaTrabaja &&
		horas <= trabajador.horasMaximasSemanales &&
		!c.quedaSinDescanso(turno, trabajador)
}

func (c *CuadranteSemanal) quedaSinDescanso(turno Turno, trabajador *Trabajador) bool {
	contiguo, existe := turno.contiguoSinDescanso()
	_, trabaja := c.asignaciones[contiguo][trabajador]
	return existe && trabaja
}

type PuestoSinCubrir struct {
	turno  Turno
	puesto Puesto
	faltan uint
}

type PuestoSinHabilidad struct {
	turno      Turno
	trabajador *Trabajador
	puesto     Puesto
}

type TrabajadorConExcesoDeHoras struct {
	trabajador     *Trabajador
	horasAsignadas uint
	horasContrato  uint
}

func (c *CuadranteSemanal) Revisar() []Fallo {
	return slices.Concat(
		comoFallos(c.PuestosSinCubrir()),
		comoFallos(c.PuestosSinHabilidad()),
		comoFallos(c.TrabajadoresNoDisponibles()),
		comoFallos(c.TrabajadoresSinDescanso()),
		comoFallos(c.TrabajadoresConExcesoDeHoras()),
	)
}

func comoFallos[T Fallo](lista []T) []Fallo {
	fallos := make([]Fallo, 0, len(lista))
	for _, fallo := range lista {
		fallos = append(fallos, fallo)
	}
	return fallos
}

func (c *CuadranteSemanal) PuestosSinCubrir() []PuestoSinCubrir {
	var sinCubrir []PuestoSinCubrir
	for _, turno := range turnosDeLaSemana() {
		asignadas := c.personasPorPuesto(turno)
		for _, puesto := range puestosDelLocal {
			necesarias := c.plazas[turno][puesto]
			if asignadas[puesto] < necesarias {
				sinCubrir = append(sinCubrir, PuestoSinCubrir{
					turno:  turno,
					puesto: puesto,
					faltan: necesarias - asignadas[puesto],
				})
			}
		}
	}
	return sinCubrir
}

func (c *CuadranteSemanal) personasPorPuesto(turno Turno) map[Puesto]uint {
	personas := make(map[Puesto]uint)
	for _, puesto := range c.asignaciones[turno] {
		personas[puesto]++
	}
	return personas
}

func (c *CuadranteSemanal) PuestosSinHabilidad() []PuestoSinHabilidad {
	var sinHabilidad []PuestoSinHabilidad
	for _, turno := range turnosDeLaSemana() {
		for _, trabajador := range c.trabajadoresDelTurno(turno) {
			puesto := c.asignaciones[turno][trabajador]
			if !trabajador.sabeOcupar(puesto) {
				sinHabilidad = append(sinHabilidad, PuestoSinHabilidad{
					turno:      turno,
					trabajador: trabajador,
					puesto:     puesto,
				})
			}
		}
	}
	return sinHabilidad
}

func (c *CuadranteSemanal) trabajadoresDelTurno(turno Turno) []*Trabajador {
	asignaciones := c.asignaciones[turno]
	return slices.SortedFunc(maps.Keys(asignaciones), func(a, b *Trabajador) int {
		return cmp.Or(
			cmp.Compare(a.nombre, b.nombre),
			cmp.Compare(posicionDelPuesto(asignaciones[a]), posicionDelPuesto(asignaciones[b])),
		)
	})
}

type TrabajadorNoDisponible struct {
	turno      Turno
	trabajador *Trabajador
	puesto     Puesto
}

func (c *CuadranteSemanal) TrabajadoresNoDisponibles() []TrabajadorNoDisponible {
	var noDisponibles []TrabajadorNoDisponible
	for _, turno := range turnosDeLaSemana() {
		for _, trabajador := range c.trabajadoresDelTurno(turno) {
			if !trabajador.disponible(turno) {
				noDisponibles = append(noDisponibles, TrabajadorNoDisponible{
					turno:      turno,
					trabajador: trabajador,
					puesto:     c.asignaciones[turno][trabajador],
				})
			}
		}
	}
	return noDisponibles
}

type TrabajadorSinDescanso struct {
	trabajador   *Trabajador
	noche        Turno
	diaSiguiente Turno
}

func (c *CuadranteSemanal) TrabajadoresSinDescanso() []TrabajadorSinDescanso {
	var sinDescanso []TrabajadorSinDescanso
	for i := range len(diasDeLaSemana) - 1 {
		noche := Turno{dia: diasDeLaSemana[i], franja: FranjaNoche}
		diaSiguiente := Turno{dia: diasDeLaSemana[i+1], franja: FranjaDia}
		for _, trabajador := range c.trabajadoresDelTurno(noche) {
			if _, trabaja := c.asignaciones[diaSiguiente][trabajador]; trabaja {
				sinDescanso = append(sinDescanso, TrabajadorSinDescanso{
					trabajador:   trabajador,
					noche:        noche,
					diaSiguiente: diaSiguiente,
				})
			}
		}
	}
	return sinDescanso
}

func (c *CuadranteSemanal) TrabajadoresConExcesoDeHoras() []TrabajadorConExcesoDeHoras {
	var conExceso []TrabajadorConExcesoDeHoras
	turnos := c.turnosPorTrabajador()
	for trabajador, turnosAsignados := range turnos {
		horas := turnosAsignados * horasPorTurno
		if horas > trabajador.horasMaximasSemanales {
			conExceso = append(conExceso, TrabajadorConExcesoDeHoras{
				trabajador:     trabajador,
				horasAsignadas: horas,
				horasContrato:  trabajador.horasMaximasSemanales,
			})
		}
	}
	slices.SortFunc(conExceso, func(a, b TrabajadorConExcesoDeHoras) int {
		return cmp.Or(
			cmp.Compare(a.trabajador.nombre, b.trabajador.nombre),
			cmp.Compare(a.horasAsignadas, b.horasAsignadas),
			cmp.Compare(a.horasContrato, b.horasContrato),
		)
	})
	return conExceso
}

func (c *CuadranteSemanal) turnosPorTrabajador() map[*Trabajador]uint {
	turnos := make(map[*Trabajador]uint)
	for _, asignaciones := range c.asignaciones {
		for trabajador := range asignaciones {
			turnos[trabajador]++
		}
	}
	return turnos
}
