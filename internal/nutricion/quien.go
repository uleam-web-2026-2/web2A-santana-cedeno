package nutricion

// Quien es la persona que pide algo, como la ve el negocio. El negocio no
// sabe de tokens ni de roles: solo su nombre y si administra (el
// veterinario). Lo arma cada puerta desde el token: transporte para HTTP
// y herramientas para MCP. Así la regla de permisos vive en un solo lugar,
// el servicio, y la IA no puede saltársela.
type Quien struct {
	Nombre     string
	Administra bool // ve todos los registros y cambia el estado de los planes
}

// puedeVer: quien administra ve todo; los demás, solo lo suyo.
func (q Quien) puedeVer(dueno string) bool {
	return q.Administra || dueno == q.Nombre
}

// filtro: el dueño por el que se filtra una lista ("" = todos).
func (q Quien) filtro() string {
	if q.Administra {
		return ""
	}
	return q.Nombre
}
