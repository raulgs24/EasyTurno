package easyturno

type Demanda map[Puesto]uint

type Pizzeria struct {
	demandaHabitual         Demanda
	demandaNocheFinDeSemana Demanda
}

func NewPizzeria(demandaHabitual, demandaNocheFinDeSemana Demanda) *Pizzeria {
	return &Pizzeria{
		demandaHabitual:         demandaHabitual,
		demandaNocheFinDeSemana: demandaNocheFinDeSemana,
	}
}

func (p *Pizzeria) demandaDe(turno Turno) Demanda {
	if turno.esNocheDeFinDeSemana() {
		return p.demandaNocheFinDeSemana
	}
	return p.demandaHabitual
}
