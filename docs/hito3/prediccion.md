# Predicción del cambio del cliente (criterios 8 y 9)

Escrita antes de tocar el código, el domingo 6 de diciembre de 2026, en la rama
`cambio-del-cliente`. Solo cubre los criterios 8 (pago en efectivo en el local) y 9 (cancelar
con el pago por confirmar). DeUna (criterios 1 a 7) va después y no está aquí.

En NutriMascota, el «registro» que se paga es el **plan nutricional**. Su estado de pagado es
`pagado`, y el rol del negocio es el **veterinario**.

## Cómo pensamos hacerlo

- La solicitud de pago que ya guarda la API (`solicitudes_pago`) suma el **medio**
  (`tarjeta` o `efectivo`), la **hora en que vence** y el **comprobante**. También suma tres
  estados nuevos: `por_confirmar`, `vencido` y `anulado`.
- Pagar en efectivo no pasa por la cola ni por el microservicio de pagos. Deja la solicitud
  `por_confirmar` con vencimiento a las 2 horas, y el plan no cambia de estado.
- El veterinario confirma sin comprobante. Entonces la solicitud queda `aprobado`, el plan
  pasa a `pagado` igual que con tarjeta, y sale el aviso por WebSocket. Otro rol recibe 403.
- El vencimiento se revisa al leer la solicitud, comparando con un reloj que el servicio
  recibe. Así la prueba adelanta el reloj y no espera 2 horas. Una solicitud vencida o
  anulada deja el plan libre para pagarse otra vez. Uno ya pagado, por cualquier medio, no.
- Si el veterinario cancela el plan mientras el pago está `por_confirmar`, el pago pasa a
  `anulado`. Si después llega la confirmación, la API responde 409 y el plan sigue cancelado.
- No se toca nada de `pagos/` ni ninguna prueba que ya existía.

## Archivos que creemos que vamos a tocar

| Archivo | Por qué |
| --- | --- |
| `internal/nutricion/pago.go` | La solicitud suma medio, vencimiento y comprobante. Van ahí los estados `por_confirmar`, `vencido` y `anulado`, los errores nuevos (pago anulado o vencido) y los métodos nuevos que el servicio pide al repositorio de pagos. |
| `internal/nutricion/pagar.go` | Va ahí `PagarEnEfectivo`: deja la solicitud por confirmar a 2 horas. Va también `ConfirmarPago`: solo el veterinario, plan a `pagado` y aviso. Se agrega el vencimiento al leer la última solicitud, y la regla de «un pago a la vez» deja libre al vencido y al anulado. |
| `internal/nutricion/servicio.go` | El reloj del servicio (para la prueba del vencimiento). `CambiarEstado` a `cancelado` anula el pago que esté por confirmar. |
| `internal/nutricion/memoria_pagos.go` (nuevo) | Un repositorio de pagos en memoria, como los otros de `memoria.go`, para que las pruebas corran sin base de datos. |
| `internal/almacen/pagos.go` | Los métodos nuevos del repositorio con GORM: guardar la solicitud sin mensaje en la cola y cambiar su estado solo si sigue por confirmar. |
| `internal/transporte/pagos.go` | `POST /planes/{id}/pago` acepta el medio `efectivo`, y se agrega la ruta nueva `POST /planes/{id}/pago/confirmar` para el veterinario. |
| `internal/transporte/dtos.go` | La petición del pago suma `medio`, la de confirmar lleva `comprobante`, y la respuesta muestra el medio y la hora en que vence. |
| `internal/transporte/errores.go` | Los errores nuevos se traducen a HTTP: 409 para el pago anulado, vencido o que ya no está por confirmar. |
| `internal/transporte/criterios_test.go` (nuevo) | `TestCriterio8…` y `TestCriterio9…`: por HTTP, con los repositorios en memoria y el reloj adelantado. |
| `docs/openapi.yaml` | El contrato al día: el medio en el pago, la ruta de confirmar y las respuestas 403 y 409. Está en `docs/`, así que no cuenta para la medición. |

Creemos que **no** vamos a tocar `main.go`, `migrar.go` (las columnas nuevas las agrega
`AutoMigrate`), el cliente web, GraphQL (eso es del criterio 7) ni nada de `pagos/`.
