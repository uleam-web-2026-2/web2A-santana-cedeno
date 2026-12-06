# Pruebas con usuarios · resultados

Formato del anexo B. En cada tarea: «Sí», «Con ayuda» o «No», con el tiempo (m:ss).
Si una persona se trabó en dos lugares, van separados por punto y coma.

## Tabla de resultados

| Persona | Fecha | Perfil | Consentimiento | No es del curso | Tarea 1 | Tarea 2 | Tarea 3 | Tarea 4 | Dónde se trabó | SUS |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| P1 | | | | | | | | | | |
| P2 | | | | | | | | | | |
| P3 | | | | | | | | | | |
| P4 | | | | | | | | | | |
| P5 | | | | | | | | | | |

## Tabla del SUS

Las diez respuestas de cada persona, del 1 al 5. Puntaje: impares (respuesta − 1), pares
(5 − respuesta), suma × 2,5.

| Persona | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | Puntaje |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| P1 | | | | | | | | | | | |
| P2 | | | | | | | | | | | |
| P3 | | | | | | | | | | | |
| P4 | | | | | | | | | | | |
| P5 | | | | | | | | | | | |

## Tabla de problemas

El texto de «Problema» se copia, tal cual, de la celda «Dónde se trabó» de al menos una de
las personas de «Lo vieron». Cada cambio va en un commit posterior a la prueba que toca
archivos fuera de `docs/`, con su captura del antes y del después en esta carpeta.

| Problema | Lo vieron | Qué cambiamos | Commit | Antes / después |
| --- | --- | --- | --- | --- |
| | | | | |
| | | | | |
| | | | | |

## Revisión heurística del equipo (no es una prueba con usuarios)

El 2026-12-06 el equipo recorrió las cuatro tareas del guion en el cliente, como si fuera alguien
nuevo, y anotó dónde la página no ayudaba (heurísticas de Nielsen). **No reemplaza a las cinco
pruebas con personas**: nadie de fuera del curso participó, así que nada de esto va en las tablas
de arriba ni cuenta como «Lo vieron». Las capturas están en `heuristica/`.

| # | Problema que vimos | Heurística | Qué cambiamos | Commit | Antes / después |
| --- | --- | --- | --- | --- | --- |
| 1 | En «Mis planes», «Mis citas» y el detalle del plan, la mascota sale como un número («2», «Mascota #2») que el dueño nunca vio. | Coincidencia con el mundo real | Se muestra el nombre de la mascota («Rocky»). | `fix(cliente): la mascota por su nombre…` | `1_mascota_planes_antes.png` / `1_mascota_planes_despues.png`; `1_mascota_citas_antes.png` / `1_mascota_citas_despues.png` |
| 2 | Al pagar con el cupón, el total dice «$25.00 antes del descuento»: no dice cuánto se va a cobrar. | Visibilidad del estado | «Total a pagar: $22.50 ($25.00 − 10 % del cupón)», y cambia al borrar o cambiar el cupón. | `fix(cliente): el total a pagar…` | `2_total_antes.png` / `2_total_despues.png` |
| 3 | El calendario de la cita deja elegir días pasados y el error sale recién después de enviar. | Prevención de errores | Los calendarios de cita y de plan empiezan hoy, «Termina» no puede ir antes de «Empieza», y si el navegador frena el envío el motivo queda escrito en el formulario. | `fix(cliente): las fechas empiezan hoy…` | `3_fecha_antes.png` / `3_fecha_despues.png` |
| 4 | El peso es texto libre sin unidad: «12,5» quedó guardado sin saber si son kg. | Prevención de errores | La etiqueta dice «Peso (kg)»; si se escribe solo el número (con coma o punto) se guarda como «12,5 kg». | `fix(cliente): el peso en kg…` | `4_peso_antes.png` / `4_peso_despues.png` |

Vimos dos detalles más que quedaron pendientes: la casilla de «Crear cuenta» tutea («¿Podemos
escribirte…?») cuando el resto de la página trata de usted, y «Sugerir con IA» solo llena el
formulario sin decir que después hay que pulsar «Pedir el plan».
