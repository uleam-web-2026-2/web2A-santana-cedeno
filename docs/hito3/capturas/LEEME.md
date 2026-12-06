# Capturas de respaldo de la demostración

Una captura por cada demostración en vivo (apartado 10 del enunciado). Las de esta
carpeta se tomaron el 2026-12-05 con todo corriendo en la máquina (API en :8080,
pagos en :8091, cliente en :5173 y PostgreSQL local), con las cuentas de la hoja.

| Archivo | Qué muestra |
| --- | --- |
| `01_pago_con_cupon.png` | Ana paga el plan 9 con el cupón BIENVENIDA10: $22.50 en vez de $25.00 y el plan en «Pagado» |
| `02_pagos_apagado.png` | Con pagos apagado, Ana paga el plan 10: el pago queda «pendiente» y la API sigue respondiendo |
| `03_pagos_vuelve.png` | Al encender pagos, el pago del plan 10 se aprueba y la página se actualiza sola |
| `03_cobros.txt` | La tabla `cobros` de la base de pagos: el plan 10 se cobró una sola vez |
| `04_websocket.png` | Luis activa el plan 11 y el aviso llega a la ventana de Ana sin recargar |
| `05_graphql.png` | La pantalla de Reportes de Luis: planes por estado, ventas y llegada desde la red social |
| `05_graphql_consulta.txt` | La consulta GraphQL que llena esa pantalla y su respuesta |
| `06_ia_proveedor_fallando.png` | La IA con el proveedor fallando: el mensaje y el formulario a mano siguen disponibles |
| `06_ia.png` | La sugerencia de la IA (Gemini) llena la descripción y la fecha del plan. Tomada en el sitio publicado, https://nutricion-mascotas.onrender.com |
| `07_mcp.png` | Luis cambia el plan 11 a «Finalizado» por MCP y el aviso llega a la ventana de Ana |
| `07_mcp_peticion.txt` | La llamada a la herramienta `cambiar_estado` en `/mcp` y su respuesta |
