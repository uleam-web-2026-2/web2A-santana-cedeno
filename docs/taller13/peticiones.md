# Semana 13 · las seis peticiones del hito 2

| Petición | Antes (taller 12) | Con el WebSocket | Con el reto |
| --- | --- | --- | --- |
| 1 sin token | 401 | 401 | 401 |
| 2 login | 200 | 200 | 200 |
| 3 con token | 200 | 200 | 200 |
| 4 rol sin permiso | 403 | 403 | 403 |
| 5 cambio permitido | 200 | 200 | 200 |
| 6 transición prohibida | 422 | 422 | 422 |

La columna «Con el reto» se llena solo si hicieron el reto.
Antes de cada vuelta, el servidor se arrancó otra vez: el límite del taller 12
cuenta los inicios de sesión durante un minuto.

## Cómo se corrieron

- Son las mismas peticiones de `docs/hito2_bruno/` (1 `GET /mascotas` sin token,
  2 `POST /login` de Ana Cliente, 3 `GET /mascotas` con el token de Ana,
  4 Ana hace `PATCH /planes/{id}`, 5 Luis Veterinario pasa el plan de `pendiente`
  a `activo`, 6 Luis intenta volverlo a `pendiente`), enviadas con `curl` contra
  la API en `http://localhost:8080`, con PostgreSQL 17 local.
- Antes de la petición 4 se crea un plan nuevo con `POST /planes` y el token de
  Ana (201), porque la petición 5 gasta el plan.
- «Antes (taller 12)»: compilado desde la rama `taller12`. Salida en
  `seis_antes.txt` y registro del servidor en `seis_antes_servidor.txt`.
- «Con el WebSocket» y «Con el reto»: compilado con los cambios del taller 13,
  que ya incluyen el reto (el aviso `plan_nuevo` a los veterinarios). Fueron dos
  vueltas separadas, con el servidor arrancado otra vez entre ellas. Salidas en
  `seis_websocket.txt` / `seis_reto.txt` y sus `*_servidor.txt`.
- Los códigos no cambiaron. `duenos_en_la_base.txt` muestra que los planes
  creados con el taller 12 (3 y 4) quedaron sin dueño y los creados con el
  taller 13 (5 y 6) quedaron a nombre de `Ana Cliente`, tomado del token.
