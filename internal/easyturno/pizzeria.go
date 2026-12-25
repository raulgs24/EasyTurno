package easyturno

import (
	"errors"
	"slices"
)

var (
	ErrSinDemandaHabitual         = errors.New("falta decir cuánta gente hace falta habitualmente")
	ErrSinDemandaNocheFinDeSemana = errors.New("falta decir cuánta gente hace falta las noches de fin de semana")
	ErrTrabajadorRepetido         = errors.New("ya hay un trabajador con ese nombre completo")
)

type Demanda map[Puesto]uint

type Pizzeria struct {
	trabajadores            []Trabajador
	demandaHabitual         Demanda
	demandaNocheFinDeSemana Demanda
}

func NewPizzeria(demandaHabitual, demandaNocheFinDeSemana Demanda) (*Pizzeria, error) {
	if len(demandaHabitual) == 0 {
		return nil, ErrSinDemandaHabitual
	}
	if len(demandaNocheFinDeSemana) == 0 {
		return nil, ErrSinDemandaNocheFinDeSemana
	}

	return &Pizzeria{
		demandaHabitual:         demandaHabitual,
		demandaNocheFinDeSemana: demandaNocheFinDeSemana,
	}, nil
}

func (p *Pizzeria) demandaDe(turno Turno) Demanda {
	if turno.esNocheDeFinDeSemana() {
		return p.demandaNocheFinDeSemana
	}
	return p.demandaHabitual
}

func (p *Pizzeria) DaDeAlta(nombreCompleto string, turnosDeContrato uint, habilidades []Puesto) error {
	trabajador, err := NewTrabajador(nombreCompleto, turnosDeContrato, habilidades)
	if err != nil {
		return err
	}
	return p.guarda(*trabajador)
}

func (p *Pizzeria) DaDeAltaExtra(nombreCompleto string, turnosDeContrato uint, habilidades []Puesto) error {
	extra, err := NewExtra(nombreCompleto, turnosDeContrato, habilidades)
	if err != nil {
		return err
	}
	return p.guarda(*extra)
}

func (p *Pizzeria) guarda(trabajador Trabajador) error {
	if p.tieneA(trabajador.nombreCompleto) {
		return ErrTrabajadorRepetido
	}
	p.trabajadores = append(p.trabajadores, trabajador)
	return nil
}

func (p *Pizzeria) tieneA(nombreCompleto string) bool {
	return slices.ContainsFunc(p.trabajadores, func(trabajador Trabajador) bool {
		return trabajador.nombreCompleto == nombreCompleto
	})
}

func (p *Pizzeria) Cuadrar(ausencias Ausencias) Cuadrante {
	cuadrante := make(Cuadrante)
	for _, turno := range turnosDeLaSemana() {
		cuadrante[turno] = p.cubre(turno, ausencias)
	}
	return cuadrante
}

func (p *Pizzeria) cubre(turno Turno, ausencias Ausencias) map[string]Puesto {
	ocupados := make(map[string]Puesto)
	demanda := p.demandaDe(turno)
	disponibles := p.disponibles(turno, ausencias)
	for _, puesto := range puestosDelLocal {
		for range demanda[puesto] {
			ocupa(puesto, disponibles, ocupados, make(map[string]bool))
		}
	}
	return ocupados
}

func (p *Pizzeria) disponibles(turno Turno, ausencias Ausencias) []Trabajador {
	var disponibles []Trabajador
	for _, trabajador := range p.trabajadores {
		if trabajador.puedeTrabajar(turno) && !ausencias.falta(trabajador.nombreCompleto, turno) {
			disponibles = append(disponibles, trabajador)
		}
	}
	return disponibles
}

func ocupa(puesto Puesto, disponibles []Trabajador, ocupados map[string]Puesto, yaProbados map[string]bool) bool {
	for _, trabajador := range disponibles {
		nombre := trabajador.nombreCompleto
		if yaProbados[nombre] || !trabajador.sabeOcupar(puesto) {
			continue
		}
		yaProbados[nombre] = true
		puestoActual, ocupado := ocupados[nombre]
		if !ocupado || ocupa(puestoActual, disponibles, ocupados, yaProbados) {
			ocupados[nombre] = puesto
			return true
		}
	}
	return false
}
