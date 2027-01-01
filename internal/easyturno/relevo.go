package easyturno

type relevo struct {
	turno Turno
	sale  string
}

func (c Cuadrante) trabaja(trabajador Trabajador, turno Turno) bool {
	_, trabaja := c[turno][trabajador.nombreCompleto]
	return trabaja
}

func (c Cuadrante) cambia(turno Turno, sale, entra Trabajador) {
	c[turno][entra.nombreCompleto] = c[turno][sale.nombreCompleto]
	delete(c[turno], sale.nombreCompleto)
}
