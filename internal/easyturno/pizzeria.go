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
	trabajador, err := newTrabajador(nombreCompleto, turnosDeContrato, habilidades)
	if err != nil {
		return err
	}
	return p.guarda(trabajador)
}

func (p *Pizzeria) DaDeAltaExtra(nombreCompleto string, turnosDeContrato uint, habilidades []Puesto) error {
	extra, err := newExtra(nombreCompleto, turnosDeContrato, habilidades)
	if err != nil {
		return err
	}
	return p.guarda(extra)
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

func (p *Pizzeria) Cuadrar(ausencias Ausencias) (Cuadrante, []PuestoSinCubrir, map[string]int) {
	cuadrante, sinCubrir := p.cubreLaSemana(ausencias)
	p.completaContratos(ausencias, cuadrante)
	return cuadrante, sinCubrir, p.porDebajoDelContrato(cuadrante)
}

func (p *Pizzeria) porDebajoDelContrato(cuadrante Cuadrante) map[string]int {
	porDebajo := make(map[string]int)
	for _, trabajador := range p.trabajadores {
		pendientes := cuadrante.turnosPendientes(trabajador)
		if pendientes > 0 {
			porDebajo[trabajador.nombreCompleto] = pendientes
		}
	}
	return porDebajo
}

func (p *Pizzeria) completaContratos(ausencias Ausencias, cuadrante Cuadrante) {
	for _, trabajador := range p.trabajadores {
		for range cuadrante.turnosPendientes(trabajador) {
			p.buscaRelevo(trabajador, ausencias, cuadrante, make(map[relevo]bool))
		}
	}
}

func (p *Pizzeria) buscaRelevo(entra Trabajador, ausencias Ausencias, cuadrante Cuadrante, yaProbados map[relevo]bool) bool {
	for _, turno := range turnosDeLaSemana() {
		if cuadrante.trabaja(entra, turno) || !ausencias.puedeVenir(entra, turno) {
			continue
		}
		if p.relevaEn(turno, entra, ausencias, cuadrante, yaProbados) {
			return true
		}
	}
	return false
}

func (p *Pizzeria) relevaEn(turno Turno, entra Trabajador, ausencias Ausencias, cuadrante Cuadrante, yaProbados map[relevo]bool) bool {
	for _, sale := range p.trabajadores {
		intento := relevo{turno: turno, sale: sale.nombreCompleto}
		if yaProbados[intento] || !entra.sabeOcupar(cuadrante[turno][sale.nombreCompleto]) {
			continue
		}
		yaProbados[intento] = true
		cuadrante.cambia(turno, sale, entra)
		if cuadrante.turnosPendientes(sale) <= 0 || p.buscaRelevo(sale, ausencias, cuadrante, yaProbados) {
			return true
		}
		cuadrante.cambia(turno, entra, sale)
	}
	return false
}

func (p *Pizzeria) cubreLaSemana(ausencias Ausencias) (Cuadrante, []PuestoSinCubrir) {
	cuadrante := make(Cuadrante)
	var sinCubrir []PuestoSinCubrir
	for _, turno := range turnosDeLaSemana() {
		ocupados, vacios := p.cubre(turno, ausencias, cuadrante)
		cuadrante[turno] = ocupados
		sinCubrir = append(sinCubrir, vacios...)
	}
	return cuadrante, sinCubrir
}

func (p *Pizzeria) cubre(turno Turno, ausencias Ausencias, cuadrante Cuadrante) (map[string]Puesto, []PuestoSinCubrir) {
	ocupados := make(map[string]Puesto)
	var vacios []PuestoSinCubrir
	demanda := p.demandaDe(turno)
	disponibles := p.disponibles(turno, ausencias)
	cuadrante.ordenaPorTurnosPendientes(disponibles)
	for _, puesto := range puestosDelLocal {
		faltan := cubrePlazas(puesto, demanda[puesto], disponibles, ocupados)
		if faltan > 0 {
			vacios = append(vacios, PuestoSinCubrir{turno: turno, puesto: puesto, faltan: faltan})
		}
	}
	return ocupados, vacios
}

func cubrePlazas(puesto Puesto, plazas uint, disponibles []Trabajador, ocupados map[string]Puesto) uint {
	var faltan uint
	for range plazas {
		if !ocupa(puesto, disponibles, ocupados, make(map[string]bool)) {
			faltan++
		}
	}
	return faltan
}

func (p *Pizzeria) disponibles(turno Turno, ausencias Ausencias) []Trabajador {
	var disponibles []Trabajador
	for _, trabajador := range p.trabajadores {
		if ausencias.puedeVenir(trabajador, turno) {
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
