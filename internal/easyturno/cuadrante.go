package easyturno

import (
	"cmp"
	"slices"
)

type Cuadrante map[Turno]map[string]Puesto

func (c Cuadrante) turnosDe(nombreCompleto string) int {
	turnos := 0
	for _, ocupados := range c {
		if _, trabaja := ocupados[nombreCompleto]; trabaja {
			turnos++
		}
	}
	return turnos
}

func (c Cuadrante) turnosPendientes(trabajador Trabajador) int {
	return int(trabajador.turnosDeContrato) - c.turnosDe(trabajador.nombreCompleto)
}

func (c Cuadrante) ordenaPorTurnosPendientes(trabajadores []Trabajador) {
	slices.SortStableFunc(trabajadores, func(a, b Trabajador) int {
		return cmp.Compare(c.turnosPendientes(b), c.turnosPendientes(a))
	})
}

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

func (c *CuadranteSemanal) Necesita(dia Dia, franja Franja, puesto Puesto, personas uint) {
	turno := Turno{dia: dia, franja: franja}
	if c.plazas[turno] == nil {
		c.plazas[turno] = make(map[Puesto]uint)
	}
	c.plazas[turno][puesto] = personas
}

func (c *CuadranteSemanal) Asigna(dia Dia, franja Franja, trabajador *Trabajador, puesto Puesto) {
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
			return cmp.Or(cmp.Compare(turnos[a], turnos[b]), cmp.Compare(a.nombreCompleto, b.nombreCompleto))
		})
		c.asignar(turno, elegido, puesto)
	}
}

func (c *CuadranteSemanal) puedeOcupar(turno Turno, puesto Puesto, trabajador *Trabajador) bool {
	_, yaTrabaja := c.asignaciones[turno][trabajador]
	return trabajador.sabeOcupar(puesto) &&
		!yaTrabaja
}

type PuestoSinCubrir struct {
	turno  Turno
	puesto Puesto
	faltan uint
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

func (c *CuadranteSemanal) turnosPorTrabajador() map[*Trabajador]uint {
	turnos := make(map[*Trabajador]uint)
	for _, asignaciones := range c.asignaciones {
		for trabajador := range asignaciones {
			turnos[trabajador]++
		}
	}
	return turnos
}
