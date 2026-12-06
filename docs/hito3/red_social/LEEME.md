# Llegada desde la red social

- Publicación: una historia de Instagram de la cuenta de un integrante del equipo, con el
  sticker de enlace a NutriMascota. Las historias duran 24 horas: por eso la evidencia es la
  captura `publicacion.jpg` y no un enlace permanente.
- Fecha de la publicación: 2026-12-06
- Enlace de la publicación: https://nutricion-mascotas.onrender.com/?ref=instagram
- Analítica: Cloudflare Web Analytics, activa desde el 2026-12-06 en `index.html` y
  `privacidad.html` (sitio `nutricion-mascotas.onrender.com`, sin cookies).

## Capturas

| Archivo | Qué muestra |
| --- | --- |
| `publicacion.jpg` | La historia de Instagram con el enlace a `nutricion-mascotas.onrender.com` |
| `analitica.jpg` | Cloudflare Web Analytics del 2026-12-06: 24 visitas y 102 páginas vistas, todas desde la tarde de la publicación |
| `embudo.jpg` | La pantalla de Reportes de Luis Veterinario: desde `instagram` llegaron 6, se registraron 6 y 1 pagó con el cupón |

No hay captura de las estadísticas de Instagram: la historia se publicó desde una cuenta
personal, y Instagram solo muestra el alcance y los toques en el enlace en las cuentas
profesionales o de creador. Por eso esa columna queda sin dato.

## Los números, una fuente al lado de la otra (2026-12-06, 16:37)

| Paso | Nuestra tabla (`eventos`) | Analítica (Cloudflare) | Red social (Instagram) |
| --- | --- | --- | --- |
| Llegaron por el enlace | 6 | 24 visitas al sitio | Sin dato (cuenta personal) |
| Se registraron | 6 | — | — |
| Pagaron con el cupón | 1 | — | — |

Nuestra tabla guarda a cada persona al registrarse, con el `?ref=` de su llegada: por eso
«llegaron» y «se registraron» coinciden. Las visitas que no se registraron solo las cuenta
Cloudflare; la diferencia (24 visitas frente a 6 registros) es la gente que miró y se fue.
