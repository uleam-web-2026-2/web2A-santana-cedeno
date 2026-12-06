# Cliente web de NutriMascota

Aplicación web de una sola página, en HTML, CSS y JavaScript sin compilar
(sin framework ni `npm`). Habla solo con la API: nunca con pagos ni con el
proveedor de IA.

## Dónde está publicado

- Cliente: https://nutricion-mascotas.onrender.com (sitio estático de Render)
- Enlace de la red social: https://nutricion-mascotas.onrender.com/?ref=instagram
- Aviso de privacidad: https://nutricion-mascotas.onrender.com/privacidad.html

## Cómo se usa

1. Entre a la dirección del cliente. Si llegó con `?ref=…`, arriba aparece su
   cupón (`BIENVENIDA10`, 10 % de descuento).
2. **Crear cuenta** (rol cliente) o **Ingresar**.
3. Cliente: registre a su mascota en **Mis mascotas**, pida un plan en
   **Mis planes** (a mano o con **✨ Sugerir con IA**), agende citas en
   **Mis citas**. Cuando el veterinario active el plan, ábralo y pague en el
   formulario **Pago de prueba** (4242 4242 4242 4242 se aprueba; 4000 0000
   0000 0002 se rechaza). Los avisos llegan arriba, sin recargar.
4. Veterinario: **Consultorio** (todos los planes, activar, finalizar,
   cancelar y agregar la alimentación), **Mascotas**, **Citas** y
   **Reportes** (GraphQL).

## Cómo se corre en la máquina

Con la API en `http://localhost:8080`, desde la raíz del repositorio:

```
go run ./herramientas/servir_cliente
```

y abra http://localhost:5173. La dirección de la API está en `config.js`.

## Cómo se publica en Render

Static Site · *Root Directory*: `cliente` · *Build Command*: vacío ·
*Publish Directory*: `.`. Ya está publicado en https://nutricion-mascotas.onrender.com. `config.js` apunta a
la API publicada (`API_PUBLICADA`) y `index.html` y `privacidad.html` llevan el
token de Cloudflare Web Analytics del sitio. Si el sitio cambia de nombre, hay
que cambiar esas direcciones y la de `og:image`.

## Archivos

| Archivo | Qué es |
| --- | --- |
| `index.html` | La página, con las etiquetas `og:` y la analítica |
| `app.js` | Las pantallas, el enrutador, la sesión y el WebSocket |
| `config.js` | Dirección de la API y cupón |
| `privacidad.html` | El aviso de privacidad (seis títulos) |
| `estilos.css`, `img/` | Estilos, ícono y la imagen de la tarjeta |
