# Hito 3 · Hoja del hito · NutriMascota

> Las direcciones `*.onrender.com` son las de nuestro despliegue en Render.
> Si al publicar Render les dio otro nombre, se cambian aquí y en
> `cliente/config.js`.

## 1. Direcciones y acceso

| Qué | Dirección |
| --- | --- |
| API | https://nutricion-mascotas-api.onrender.com |
| Pagos (microservicio) | https://nutricion-mascotas-pagos.onrender.com |
| Cliente web | https://nutricion-mascotas.onrender.com |
| Servidor MCP | https://nutricion-mascotas-api.onrender.com/mcp |
| Contrato publicado | https://nutricion-mascotas.onrender.com/api.html |
| `GET /salud` | API: `/salud` · Pagos: `/salud` · MCP: https://nutricion-mascotas-api.onrender.com/salud (mismo servicio) |
| Registro (pantalla) | https://nutricion-mascotas.onrender.com/#/registro · ruta de la API: `POST /registro` |
| Aviso de privacidad | https://nutricion-mascotas.onrender.com/privacidad.html |

**Usuarios de ejemplo** (inventados; los crea `go run -tags migrar .`):

| Rol | Usuario (nombre) | Correo | Contraseña |
| --- | --- | --- | --- |
| cliente | Ana Cliente | ana@nutricion-mascotas.ec | secreta |
| cliente (segundo, solo ve lo suyo) | Eva Cliente | eva@nutricion-mascotas.ec | eva-2026 |
| veterinario | Luis Veterinario | luis@nutricion-mascotas.ec | veterinario123 |

Inicio de sesión: `POST /login` con `{"usuario": "Ana Cliente", "clave": "secreta"}`; el token está en `datos.token`.

**Petición que cambia el estado de un registro:** `PATCH /planes/{id}` con el cuerpo `{"estado": "activo"}` (sobre un plan `pendiente`). La puede hacer solo el **veterinario**. Al cambiar, el dueño del plan recibe el aviso por WebSocket.

**Ruta que un rol no puede usar (403):** `PATCH /planes/{id}` con `{"estado": "activo"}` y el token de **Ana Cliente** (cliente) → 403. También `POST /detalles` y `POST /graphql` con un cliente.

**Ruta protegida para el 401:** `GET /mascotas` sin token → 401.

**Palabras de «Datos creíbles» legítimas en nuestro negocio:** «prueba», solo en el título del formulario **«Pago de prueba»** y en la nota de las tarjetas de prueba, que el enunciado pide escribir así (apartado 4.1).

## 2. El cliente

**Plataforma:** aplicación web de una sola página (HTML, CSS y JavaScript sin compilar), en `cliente/`. **Cómo se abre:** en cualquier navegador, en https://nutricion-mascotas.onrender.com (no se instala). En la máquina: `go run ./herramientas/servir_cliente` y http://localhost:5173 (ver `cliente/LEEME.md`).

| Rol | Pantalla | Rutas de la API que llama | Mensaje de carga | Mensaje «no hay datos» | Mensaje de error |
| --- | --- | --- | --- | --- | --- |
| Público | `#/registro` | `POST /registro` | — | — | El mensaje de la API (por ejemplo «Ya existe una cuenta con ese nombre o correo.») |
| Público | `#/ingresar` | `POST /login` | — | — | «Usuario o contraseña incorrectos.» |
| Cliente | `#/mascotas` (Mis mascotas) | `GET /mascotas`, `POST /mascotas` | Cargando sus mascotas… | Todavía no ha registrado mascotas. | No pudimos cargar sus mascotas. Revise su conexión e inténtelo otra vez. |
| Cliente | `#/planes` (Mis planes) | `GET /planes`, `POST /planes`, `POST /planes/sugerir`, `GET /mascotas` | Cargando sus planes… | Todavía no tiene planes de alimentación. | No pudimos cargar sus planes. Inténtelo otra vez en un momento. |
| Cliente y veterinario | `#/plan/{id}` (Plan y pago) | `GET /planes/{id}`, `GET /planes/{id}/detalles`, `GET /planes/{id}/pago`, `POST /planes/{id}/pago` | Cargando el plan… | Este plan todavía no tiene detalles de alimentación. | No pudimos abrir este plan. Vuelva a la lista e inténtelo otra vez. |
| Cliente | `#/citas` (Mis citas) | `GET /citas`, `POST /citas`, `GET /mascotas` | Cargando sus citas… | No tiene citas agendadas. | No pudimos cargar sus citas. Inténtelo otra vez en un momento. |
| Veterinario | `#/consultorio` (Consultorio) | `GET /planes`, `PATCH /planes/{id}`, `POST /detalles`, `GET /veterinario` | Cargando los planes de la clínica… | No hay planes con ese estado. | No pudimos cargar los planes de la clínica. Inténtelo otra vez. |
| Veterinario | `#/mascotas` (Mascotas) | `GET /mascotas` | Cargando sus mascotas… | Todavía no ha registrado mascotas. | No pudimos cargar sus mascotas. Revise su conexión e inténtelo otra vez. |
| Veterinario | `#/citas` (Citas) | `GET /citas` | Cargando sus citas… | No tiene citas agendadas. | No pudimos cargar sus citas. Inténtelo otra vez en un momento. |
| Veterinario | `#/reportes` (Reportes) | `POST /graphql` | Cargando los reportes… | Todavía no hay datos para los reportes. | No pudimos cargar los reportes. Inténtelo otra vez en un momento. |

Todas las pantallas con sesión abren el WebSocket `GET /ws?token=…` y muestran los avisos arriba, sin recargar.

## 3. Matriz rol × ruta

| Ruta | Sin sesión | Cliente | Veterinario | Pantalla que la usa |
| --- | --- | --- | --- | --- |
| `POST /registro` | Sí | Sí | Sí | `#/registro` |
| `POST /login` | Sí | Sí | Sí | `#/ingresar` |
| `GET /mascotas` | No (401) | Sí (las suyas) | Sí (todas) | `#/mascotas` |
| `POST /mascotas` | No (401) | Sí | Sí | `#/mascotas` |
| `GET /planes` | No (401) | Sí (los suyos) | Sí (todos) | `#/planes`, `#/consultorio` |
| `POST /planes` | No (401) | Sí | Sí | `#/planes` |
| `POST /planes/sugerir` | No (401) | Sí (10 por hora) | Sí (10 por hora) | `#/planes` |
| `GET /planes/{id}` | No (401) | Sí, si es suyo (si no, 403) | Sí | `#/plan/{id}` |
| `PATCH /planes/{id}` | No (401) | No (403) | Sí | `#/consultorio` |
| `GET /planes/{id}/detalles` | No (401) | Sí, si es suyo | Sí | `#/plan/{id}` |
| `POST /planes/{id}/pago` | No (401) | Sí, si es suyo (si no, 403) | No (403) | `#/plan/{id}` |
| `GET /planes/{id}/pago` | No (401) | Sí, si es suyo | Sí | `#/plan/{id}` |
| `POST /detalles` | No (401) | No (403) | Sí | `#/consultorio` |
| `GET /citas` | No (401) | Sí (las suyas) | Sí (todas) | `#/citas` |
| `POST /citas` | No (401) | Sí, con su mascota | Sí | `#/citas` |
| `GET /veterinario` | No (401) | No (403) | Sí | `#/consultorio` |
| `POST /graphql` | No (401) | No (403) | Sí | `#/reportes` |
| `GET /ws?token=` | No (401) | Sí (sus avisos) | Sí (sus avisos y `plan_nuevo`) | todas las de sesión |
| `POST /mcp` | No (401) | Sí (sus permisos) | Sí (sus permisos) | — (asistente de IA) |

## 4. Los mensajes de pagos

Cola: la **tabla de pendientes `cola.mensajes`** (esquema `cola`, en la base de la API). Columnas: `id`, `tema`, `cuerpo` (jsonb), `creado_en`, `procesado_en`. Cada servicio revisa los mensajes de su tema cada 2 s con `FOR UPDATE SKIP LOCKED`.

| Mensaje (`tema`) | Campos | Lo publica | Lo consume |
| --- | --- | --- | --- |
| `cobro_pedido` | `clave` (texto), `plan_id` (entero), `monto` (centavos), `cupon` (texto), `tarjeta` (16 dígitos) | La API (`POST /planes/{id}/pago`, en la misma transacción que la solicitud) | Pagos |
| `cobro_resuelto` | `clave` (texto), `plan_id` (entero), `estado` (`aprobado` o `rechazado`), `monto_cobrado` (centavos), `motivo` (texto) | Pagos | La API: pasa el plan de `activo` a `pagado` si se aprobó y avisa al dueño |

**Clave de idempotencia:** `clave`, generada por la API con `crypto/rand.Text()`; es la `PRIMARY KEY` de la tabla `cobros` de pagos (`docs/hito3/esquema.sql`). **Prueba:** `TestMismoPagoDosVecesSeCobraUnaVez` (`pagos/internal/cobros/cobros_test.go`). Cupón: `BIENVENIDA10` (10 %). Precio de un plan: 2500 centavos ($25,00).

## 5. Los avisos del WebSocket

Dirección: `wss://nutricion-mascotas-api.onrender.com/ws?token=<token>`. Sin token válido, 401 y no se abre.

| `tipo` | Cuándo | Quién lo recibe |
| --- | --- | --- |
| `estado_cambiado` | El veterinario cambia el estado de un plan (`PATCH /planes/{id}` o MCP `cambiar_estado`) | Solo el dueño del plan |
| `pago_aprobado` | Pagos aprueba el cobro y el plan pasa a `pagado` | Solo el dueño del plan |
| `pago_rechazado` | Pagos rechaza el cobro | Solo el dueño del plan |
| `plan_nuevo` | Un cliente crea un plan | Los veterinarios conectados (no quien lo creó) |

Forma: `{"tipo": "estado_cambiado", "id": 7, "estado": "activo"}`.

## 6. Los reportes de GraphQL

`POST /graphql`, con el token del **veterinario**. Sin token: 401. Con un cliente: 403.

Consulta 1 (planes por estado):

```graphql
{ planesPorEstado { estado cantidad } }
```

Consulta 2 (ventas por medio y estado del pago):

```graphql
{ ventasPorEstado { medio estado cantidad montoCobrado } }
```

Consulta 3 (embudo de la red social):

```graphql
{ embudo { origen llegaron registrados conCupon } }
```

**Límite:** profundidad máxima 6 (`graphql.MaxDepth(ProfundidadMaxima)` en `internal/consultas/consultas.go`). El esquema permite anidar sin fin por el ciclo `Plan.mascota` → `Mascota.planes`. Esta consulta tiene profundidad 8 y se rechaza:

```graphql
{ planes { mascota { planes { mascota { planes { mascota { planes { id } } } } } } } }
```

## 7. La IA

**Función del negocio:** sugerir un plan de alimentación a partir de lo que el dueño cuenta de su mascota. No guarda nada: la persona revisa la sugerencia y la confirma con `POST /planes`.

- Ruta: `POST /planes/sugerir` (con token de cualquier rol).
- Cuerpo de ejemplo: `{"texto": "Mi perro de 8 años pesa 30 kg, subió de peso y es muy inquieto"}`
- Responde: `descripcion`, `tipo_alimento`, `cantidad`, `frecuencia`, `fecha_inicio` y `aviso`.
- Proveedores: **Google Gemini** (`gemini-3.5-flash-lite`) y **Groq** (`llama-3.3-70b-versatile`).
- Variable que los cambia: **`PROVEEDOR_IA`** (`gemini` o `groq`). Claves: `GEMINI_API_KEY`, `GROQ_API_KEY`.
- Límite de uso: **10 llamadas por usuario y por hora** (`LIMITE_IA_POR_HORA`); la 11.ª responde 429.
- Si el modelo falla o tarda más de 12 s: 503 con «El asistente no está disponible en este momento. Puede llenar el formulario a mano.»

**Servidor MCP** (`/mcp`, Streamable HTTP; token en `Authorization: Bearer <token>` o en `/mcp?token=<token>`):

| Herramienta | Qué hace | ¿Cambia algo? | Argumentos de ejemplo | Rol que no la puede usar |
| --- | --- | --- | --- | --- |
| `mis_planes` | Lista los planes que la persona puede ver | No | `{"estado": "activo"}` | — (cada uno ve lo suyo) |
| `ver_plan` | Muestra un plan por su número | No | `{"id": 1}` | — (un cliente no ve el de otro: 403) |
| `crear_plan` | Crea un plan pendiente a nombre de la persona | Sí | `{"id_mascota": 1, "descripcion": "Más fibra en la dieta"}` | — |
| `cambiar_estado` | Activa, finaliza o cancela un plan | Sí | `{"id": 1, "estado": "activo"}` | **cliente** (responde «403: …» y el plan no cambia) |

## 8. El embudo

- Fecha de la publicación: 2026-12-06 (captura `docs/hito3/red_social/publicacion.jpg`)
- Red social y enlace: una historia de Instagram con el sticker de enlace (las historias duran 24 h, por eso la evidencia es la captura) · el enlace lleva a https://nutricion-mascotas.onrender.com/?ref=instagram
- Analítica: Cloudflare Web Analytics (en `cliente/index.html` y `cliente/privacidad.html`).
- Consulta del embudo: la pantalla `#/reportes` (GraphQL `embudo`) o `SELECT origen, count(*) AS llegaron, count(registro_en) AS registrados, count(operacion_en) AS con_cupon FROM eventos GROUP BY origen;`

Números del 2026-12-06 a las 16:37:

| Paso | Nuestra tabla (`eventos`) | Analítica (Cloudflare) | Red social (Instagram) |
| --- | --- | --- | --- |
| Llegaron por el enlace | 6 | 24 visitas al sitio (102 páginas vistas) | Sin dato: la historia salió de una cuenta personal, que no muestra estadísticas |
| Se registraron | 6 | — | — |
| Pagaron con el cupón | 1 | — | — |

Nuestra tabla guarda a cada persona al registrarse, con el `?ref=` de su llegada, por eso «llegaron» y «se registraron» coinciden; las visitas que no se registraron solo las cuenta Cloudflare (24 visitas frente a 6 registros). Capturas: `docs/hito3/red_social/`.

## 9. El cambio anunciado

Pull request: https://github.com/uleam-web-2026-2/web2A-santana-cedeno/pull/1 (rama `cambio-del-cliente`, sin fusionar).

Predicción: `docs/hito3/prediccion.md`, en el commit e9c49f0, antes de tocar el código. Cubre los criterios 8 y 9. Lo medido va de e9c49f0 a 2149967 («docs: listos los criterios 8 y 9»):

| Archivo | Predicho | Tocado de verdad |
| --- | --- | --- |
| `internal/nutricion/pago.go` | sí | sí (+35 −1) |
| `internal/nutricion/pagar.go` | sí | sí (+169 −14) |
| `internal/nutricion/servicio.go` | sí | sí (+9 −0) |
| `internal/nutricion/memoria_pagos.go` (nuevo) | sí | sí (+81 −0) |
| `internal/almacen/pagos.go` | sí | sí (+17 −0) |
| `internal/transporte/pagos.go` | sí | sí (+37 −1) |
| `internal/transporte/dtos.go` | sí | sí (+28 −9) |
| `internal/transporte/errores.go` | sí | sí (+6 −0) |
| `internal/transporte/criterios_test.go` (nuevo) | sí | sí (+236 −0) |

Fuera de `docs/` se tocaron 9 archivos y los 9 estaban predichos. Los 9 predichos se tocaron. Son +618 líneas y −25. En `docs/`, que no cuenta, se tocaron `openapi.yaml` (predicho) y `hito3/listos-8-9.md`.

DeUna (criterios 1 a 7) vino después, en b60abfd y 0574772, sin predicción. Las pruebas `TestCriterio2_*`, `4_*`, `5_*`, `8_*` y `9_*` están en `internal/transporte/` y pasan en el CI del pull request.

## 10. Recuadro de cumplimiento

☑ Todo publicado con HTTPS · ☑ Contrato sin «(plan)» · ☑ Cliente completo de los dos roles · ☐ Cinco pruebas con sus cambios · ☑ Embudo medido con analítica de un tercero · ☑ Pagos aparte, con su cola · ☑ Pendiente con pagos caído y cobro una sola vez · ☑ WebSocket con sesión · ☑ Reportes por GraphQL con límite · ☑ 401, 403, CORS y 429 · ☑ IA desde el servidor, con dos proveedores · ☑ Servidor MCP con los permisos del usuario · ☑ Pull request del cambio con su predicción · ☑ Integración continua en verde
