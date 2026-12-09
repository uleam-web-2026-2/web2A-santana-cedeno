// NutriMascota · cliente web sin build. Una sola página con rutas por «#».
// Habla solo con la API (window.CONFIG.api): nunca con pagos ni con la IA.
"use strict";

const API = window.CONFIG.api;

// ------------------------------------------------------------------
// Los textos de cada pantalla: carga, «no hay datos» y error. Son los
// mismos de la parte 2 de docs/hito3_hoja.md.
// ------------------------------------------------------------------
const TEXTOS = {
  mascotas: {
    carga: "Cargando sus mascotas…",
    vacio: "Todavía no ha registrado mascotas.",
    error: "No pudimos cargar sus mascotas. Revise su conexión e inténtelo otra vez.",
  },
  planes: {
    carga: "Cargando sus planes…",
    vacio: "Todavía no tiene planes de alimentación.",
    error: "No pudimos cargar sus planes. Inténtelo otra vez en un momento.",
  },
  plan: {
    carga: "Cargando el plan…",
    vacio: "Este plan todavía no tiene detalles de alimentación.",
    error: "No pudimos abrir este plan. Vuelva a la lista e inténtelo otra vez.",
  },
  citas: {
    carga: "Cargando sus citas…",
    vacio: "No tiene citas agendadas.",
    error: "No pudimos cargar sus citas. Inténtelo otra vez en un momento.",
  },
  consultorio: {
    carga: "Cargando los planes de la clínica…",
    vacio: "No hay planes con ese estado.",
    error: "No pudimos cargar los planes de la clínica. Inténtelo otra vez.",
  },
  reportes: {
    carga: "Cargando los reportes…",
    vacio: "Todavía no hay datos para los reportes.",
    error: "No pudimos cargar los reportes. Inténtelo otra vez en un momento.",
  },
};

// Las consultas de GraphQL de la pantalla de reportes. El mismo texto está
// en la parte 6 de la hoja.
const REPORTE_PLANES = "{ planesPorEstado { estado cantidad } }";
const REPORTE_VENTAS = "{ ventasPorEstado { medio estado cantidad montoCobrado } }";
const REPORTE_EMBUDO = "{ embudo { origen llegaron registrados conCupon } }";

const ESTADOS = { pendiente: "Pendiente", activo: "Activo", pagado: "Pagado", finalizado: "Finalizado", cancelado: "Cancelado" };
const PRECIO = 2500; // centavos: el mismo PrecioPlan de la API

// Los pagos: medios y estados, como los nombra la API.
const MEDIOS = { tarjeta: "Tarjeta", deuna: "DeUna", efectivo: "Efectivo" };
const ESTADOS_PAGO = { pendiente: "Pendiente", por_confirmar: "Por confirmar", aprobado: "Aprobado",
  rechazado: "Rechazado", vencido: "Vencido", anulado: "Anulado" };
const PAGO_LIBRE = ["rechazado", "vencido", "anulado"]; // se puede pagar otra vez
const fechaHora = (iso) => new Date(iso).toLocaleString("es-EC", { dateStyle: "medium", timeStyle: "short" });

// textoDelPago: qué pasa con el último pago del plan, en palabras.
function textoDelPago(p) {
  const medio = MEDIOS[p.medio] || "tarjeta";
  switch (p.estado) {
    case "pendiente":
      return `<p class="pago pendiente">Pago pendiente: lo estamos procesando. Le avisaremos aquí mismo cuando se confirme.</p>`;
    case "por_confirmar":
      return p.medio === "deuna"
        ? `<p class="pago pendiente">Pago con DeUna por confirmar. Transfiera ${dinero(p.monto)} desde DeUna con esta referencia:
            <strong class="referencia">${esc(p.referencia)}</strong>. El veterinario lo confirma con el comprobante
            antes del ${fechaHora(p.vence_en)}; le avisaremos aquí mismo.</p>`
        : `<p class="pago pendiente">Pago en efectivo por confirmar: pague ${dinero(p.monto)} en el local antes del
            ${fechaHora(p.vence_en)}. Le avisaremos aquí mismo cuando el veterinario lo confirme.</p>`;
    case "aprobado":
      return `<p class="pago aprobado">Pago aprobado (${medio}): ${dinero(p.monto_cobrado)}${p.cupon ? ` (con el cupón ${esc(p.cupon)})` : ""}${p.comprobante ? ` · comprobante ${esc(p.comprobante)}` : ""}.</p>`;
    case "vencido":
      return `<p class="pago rechazado">El pago (${medio}) venció: nadie lo confirmó a tiempo. Puede pagar otra vez.</p>`;
    case "anulado":
      return `<p class="pago rechazado">El pago (${medio}) se anuló porque el plan se canceló.</p>`;
    default:
      return `<p class="pago rechazado">Pago rechazado: ${esc(p.motivo)}. Puede intentarlo otra vez.</p>`;
  }
}

// ------------------------------------------------------------------
// Sesión: el token y el usuario, en sessionStorage (se borran al cerrar).
// ------------------------------------------------------------------
const sesion = {
  get token() { return sessionStorage.getItem("token"); },
  get usuario() { try { return JSON.parse(sessionStorage.getItem("usuario")); } catch { return null; } },
  guardar(datos) {
    sessionStorage.setItem("token", datos.token);
    sessionStorage.setItem("usuario", JSON.stringify(datos.usuario));
  },
  cerrar() { sessionStorage.removeItem("token"); sessionStorage.removeItem("usuario"); },
  get esVeterinario() { return this.usuario?.rol === "veterinario"; },
};

// ------------------------------------------------------------------
// Llegada desde la red social: ?ref=instagram guarda el origen y la hora
// de llegada, y muestra el cupón (elemento con data-cupon).
// ------------------------------------------------------------------
(function registrarLlegada() {
  const ref = new URLSearchParams(location.search).get("ref");
  if (ref && /^[a-z0-9_-]{1,30}$/i.test(ref) && !localStorage.getItem("origen")) {
    localStorage.setItem("origen", ref.toLowerCase());
    localStorage.setItem("llegada", new Date().toISOString());
  }
})();

function mostrarCupon() {
  const el = document.getElementById("cupon");
  if (localStorage.getItem("origen") && !localStorage.getItem("cuponUsado")) {
    el.textContent = `🎁 Por llegar desde nuestra publicación, tiene el cupón ${CONFIG.cupon}: 10 % de descuento en su primer plan.`;
    el.dataset.cupon = CONFIG.cupon;
    el.hidden = false;
  } else {
    el.hidden = true;
  }
}

// ------------------------------------------------------------------
// La API: fetch con el token y mensajes para el usuario.
// ------------------------------------------------------------------
class ErrorApi extends Error {
  constructor(estado, mensaje) { super(mensaje); this.estado = estado; }
}

async function api(metodo, ruta, cuerpo) {
  const cabeceras = { "Content-Type": "application/json" };
  if (sesion.token) cabeceras.Authorization = "Bearer " + sesion.token;
  let res;
  try {
    res = await fetch(API + ruta, { method: metodo, headers: cabeceras, body: cuerpo === undefined ? undefined : JSON.stringify(cuerpo) });
  } catch {
    throw new ErrorApi(0, "No hay conexión con el servidor. Revise su internet e inténtelo otra vez.");
  }
  const datos = await res.json().catch(() => ({}));
  if (res.status === 401 && ruta !== "/login") {
    sesion.cerrar();
    location.hash = "#/ingresar";
    throw new ErrorApi(401, "Su sesión terminó. Vuelva a ingresar.");
  }
  if (!res.ok) throw new ErrorApi(res.status, mensajeDe(res.status, datos));
  return datos.datos ?? null;
}

// mensajeDe convierte la respuesta de error en una frase para el usuario.
function mensajeDe(estado, datos) {
  const m = datos?.error?.mensaje || datos?.mensaje;
  if (estado === 429) return m || "Hizo muchos intentos seguidos. Espere un momento e inténtelo otra vez.";
  // 503: el servicio dice qué no está disponible y qué hacer (por ejemplo,
  // la IA caída: «puede llenar el formulario a mano»). Se muestra tal cual.
  if (estado === 503 && m) return m;
  if (estado >= 500) return "Algo falló de nuestro lado. Inténtelo otra vez en un momento.";
  if (estado === 403) return "Su cuenta no tiene permiso para hacer esto.";
  if (estado === 404) return "No encontramos lo que busca.";
  if (!m) return "No se pudo completar. Revise los datos.";
  const frase = m.charAt(0).toUpperCase() + m.slice(1);
  return /[.!?]$/.test(frase) ? frase : frase + ".";
}

async function graphql(consulta) {
  const r = await fetch(API + "/graphql", {
    method: "POST",
    headers: { "Content-Type": "application/json", Authorization: "Bearer " + sesion.token },
    body: JSON.stringify({ query: consulta }),
  }).catch(() => null);
  if (!r) throw new ErrorApi(0, TEXTOS.reportes.error);
  const datos = await r.json().catch(() => ({}));
  if (!r.ok || datos.errors) throw new ErrorApi(r.status, TEXTOS.reportes.error);
  return datos.data;
}

// ------------------------------------------------------------------
// Ayudas de pantalla
// ------------------------------------------------------------------
const $vista = document.getElementById("vista");
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const dinero = (c) => "$" + (c / 100).toFixed(2);
const estado = (e) => `<span class="estado estado-${esc(e)}">${esc(ESTADOS[e] || e)}</span>`;

// Las mascotas se muestran por su nombre, no por su número: el dueño nunca
// ve ese número. Si la lista no carga, queda el número como antes.
async function nombresDeMascotas(lista) {
  try { return new Map((await (lista ?? api("GET", "/mascotas"))).map((m) => [m.id, m.nombre])); }
  catch { return new Map(); }
}
// La fecha de hoy en la hora del navegador, como la piden los <input type=date>
// (AAAA-MM-DD): sirve de mínimo para no elegir días que ya pasaron.
const hoy = () => new Date().toLocaleDateString("sv-SE");
const mascota = (nombres, id) => (nombres.has(id) ? esc(nombres.get(id)) : `#${id}`);

function avisar(texto, tipo = "info") {
  const el = document.getElementById("aviso");
  el.textContent = texto;
  el.className = "aviso aviso-" + tipo;
  el.hidden = false;
  clearTimeout(avisar.t);
  avisar.t = setTimeout(() => (el.hidden = true), 8000);
}

// Los tres momentos de una lista: carga, vacío y error (textos de TEXTOS).
function cargando(clave) { return `<p class="momento carga">${TEXTOS[clave].carga}</p>`; }
function vacio(clave) { return `<p class="momento vacio">${TEXTOS[clave].vacio}</p>`; }
function fallo(clave) { return `<p class="momento error">${TEXTOS[clave].error}</p>`; }

function formulario(el, enviar) {
  // Si el navegador frena el envío (por ejemplo, una fecha que ya pasó), el
  // motivo queda escrito en el formulario y no solo en un globo que se va.
  el.addEventListener("invalid", (e) => {
    if (el.dataset.frenado) return; // solo el primer campo con problema
    el.dataset.frenado = "1";
    setTimeout(() => delete el.dataset.frenado);
    const salida = el.querySelector(".resultado");
    const campo = e.target.closest("label")?.firstChild?.textContent.trim();
    if (salida) { salida.textContent = `${campo ? campo + ": " : ""}${e.target.validationMessage}`; salida.className = "resultado error"; }
  }, true);
  el.addEventListener("submit", async (e) => {
    e.preventDefault();
    const boton = el.querySelector("button[type=submit]");
    const salida = el.querySelector(".resultado");
    if (boton) boton.disabled = true;
    if (salida) { salida.textContent = ""; salida.className = "resultado"; }
    try {
      await enviar(Object.fromEntries(new FormData(el)));
    } catch (err) {
      if (salida) { salida.textContent = err.message; salida.className = "resultado error"; } else avisar(err.message, "error");
    } finally {
      if (boton) boton.disabled = false;
    }
  });
}

function pintarMenu() {
  const u = sesion.usuario;
  const enlaces = !u
    ? [["#/ingresar", "Ingresar"], ["#/registro", "Crear cuenta"]]
    : sesion.esVeterinario
      ? [["#/consultorio", "Consultorio"], ["#/mascotas", "Mascotas"], ["#/citas", "Citas"], ["#/reportes", "Reportes"]]
      : [["#/planes", "Mis planes"], ["#/mascotas", "Mis mascotas"], ["#/citas", "Mis citas"]];
  document.getElementById("menu").innerHTML =
    enlaces.map(([h, t]) => `<a href="${h}" ${location.hash.startsWith(h) ? 'aria-current="page"' : ""}>${t}</a>`).join("") +
    (u ? ` <span class="quien">${esc(u.nombre)}</span> <button id="salir" class="enlace">Salir</button>` : "");
  document.getElementById("salir")?.addEventListener("click", () => { sesion.cerrar(); cerrarAvisos(); location.hash = "#/"; });
}

// ------------------------------------------------------------------
// Avisos en tiempo real: WebSocket con el token en la dirección.
// ------------------------------------------------------------------
let ws = null;
function abrirAvisos() {
  if (!sesion.token || ws) return;
  ws = new WebSocket(API.replace(/^http/, "ws") + "/ws?token=" + encodeURIComponent(sesion.token));
  ws.onmessage = (m) => {
    let av;
    try { av = JSON.parse(m.data); } catch { return; }
    const textos = {
      estado_cambiado: `Su plan #${av.id} pasó a «${ESTADOS[av.estado] || av.estado}».`,
      plan_nuevo: `Llegó un plan nuevo (#${av.id}) para revisar.`,
      pago_aprobado: `El pago de su plan #${av.id} fue aprobado. ¡Gracias!`,
      pago_rechazado: `El pago de su plan #${av.id} fue rechazado. Puede intentarlo con otra tarjeta.`,
    };
    avisar(textos[av.tipo] || `Hubo un cambio en el plan #${av.id}.`, av.tipo === "pago_rechazado" ? "error" : "exito");
    // La pantalla abierta se actualiza sola, sin recargar.
    const r = rutaActual();
    if (r.startsWith("#/plan") || r === "#/consultorio") mostrar();
  };
  ws.onclose = () => { ws = null; if (sesion.token) setTimeout(abrirAvisos, 5000); };
}
function cerrarAvisos() { if (ws) { ws.onclose = null; ws.close(); ws = null; } }

// ------------------------------------------------------------------
// Pantallas
// ------------------------------------------------------------------
function inicio() {
  $vista.innerHTML = `
    <section class="portada">
      <h1>La alimentación correcta para su mascota</h1>
      <p>Cuéntenos cómo es su perro, gato o conejo. Le sugerimos un plan de alimentación y un
        veterinario lo revisa antes de activarlo. Pague en línea y reciba los avisos al instante.</p>
      <p>${sesion.usuario
        ? `<a class="boton" href="${sesion.esVeterinario ? "#/consultorio" : "#/planes"}">Ir a mis planes</a>`
        : `<a class="boton" href="#/registro">Crear mi cuenta</a> <a class="boton secundario" href="#/ingresar">Ya tengo cuenta</a>`}</p>
    </section>
    <section class="pasos">
      <div><h3>1 · Registre a su mascota</h3><p>Nombre, especie, peso y cómo está de salud.</p></div>
      <div><h3>2 · Pida su plan</h3><p>Escríbalo usted o use «Sugerir con IA».</p></div>
      <div><h3>3 · El veterinario lo activa</h3><p>Lo revisa, agrega la alimentación y lo activa.</p></div>
      <div><h3>4 · Pague y listo</h3><p>${dinero(PRECIO)} por plan, con su cupón si lo tiene.</p></div>
    </section>`;
}

function ingresar() {
  $vista.innerHTML = `
    <section class="tarjeta angosta">
      <h1>Ingresar</h1>
      <form id="f">
        <label>Nombre o correo <input name="usuario" required autocomplete="username"></label>
        <label>Contraseña <input name="clave" type="password" required autocomplete="current-password"></label>
        <button type="submit">Ingresar</button>
        <p class="resultado"></p>
      </form>
      <p>¿No tiene cuenta? <a href="#/registro">Créela aquí</a>.</p>
    </section>`;
  formulario(document.getElementById("f"), async (d) => {
    const datos = await api("POST", "/login", { usuario: d.usuario.trim(), clave: d.clave });
    sesion.guardar(datos);
    abrirAvisos();
    location.hash = sesion.esVeterinario ? "#/consultorio" : "#/planes";
  });
}

function registro() {
  $vista.innerHTML = `
    <section class="tarjeta angosta">
      <h1>Crear cuenta</h1>
      <form id="f">
        <label>Su nombre <input name="nombre" required minlength="3" maxlength="60" autocomplete="name"></label>
        <label>Correo <input name="correo" type="email" required autocomplete="email"></label>
        <label>Contraseña (8 o más caracteres) <input name="clave" type="password" required minlength="8" autocomplete="new-password"></label>
        <label class="casilla"><input type="checkbox" name="acepta_contacto">
          ¿Podemos escribirte para una pregunta corta sobre tu experiencia?</label>
        <p class="nota">Lea nuestro <a href="privacidad.html">aviso de privacidad</a> antes de crear su cuenta.</p>
        <button type="submit">Crear cuenta</button>
        <p class="resultado"></p>
      </form>
    </section>`;
  formulario(document.getElementById("f"), async (d) => {
    const datos = await api("POST", "/registro", {
      nombre: d.nombre.trim(), correo: d.correo.trim(), clave: d.clave,
      origen: localStorage.getItem("origen") || "directo",
      llegada_en: localStorage.getItem("llegada") || new Date().toISOString(),
      acepta_contacto: d.acepta_contacto === "on",
    });
    sesion.guardar(datos);
    abrirAvisos();
    avisar("¡Bienvenido! Empiece registrando a su mascota.", "exito");
    location.hash = "#/mascotas";
  });
}

async function mascotas() {
  const vet = sesion.esVeterinario;
  $vista.innerHTML = `
    <h1>${vet ? "Mascotas de la clínica" : "Mis mascotas"}</h1>
    <div id="lista">${cargando("mascotas")}</div>
    ${vet ? "" : `
    <section class="tarjeta">
      <h2>Registrar una mascota</h2>
      <form id="f" class="rejilla">
        <label>Nombre <input name="nombre" required minlength="2" maxlength="40"></label>
        <label>Especie <select name="especie" required>
          <option value="perro">Perro</option><option value="gato">Gato</option><option value="conejo">Conejo</option>
          <option value="ave">Ave</option><option value="otro">Otro</option></select></label>
        <label>Raza <input name="raza" placeholder="Mestizo"></label>
        <label>Peso (kg) <input name="peso" inputmode="decimal" placeholder="12,5" maxlength="20"></label>
        <label class="ancho">Estado de salud <input name="estado_salud" placeholder="Sano, con sobrepeso, alergia al pollo…"></label>
        <button type="submit">Guardar mascota</button>
        <p class="resultado"></p>
      </form>
    </section>`}`;
  const pintar = async () => {
    const el = document.getElementById("lista");
    try {
      const lista = await api("GET", "/mascotas");
      el.innerHTML = !lista.length ? vacio("mascotas") : `<table><thead><tr><th>#</th><th>Nombre</th><th>Especie</th><th>Raza</th><th>Peso</th><th>Salud</th>${vet ? "<th>Dueño</th>" : ""}</tr></thead><tbody>${lista.map((m) =>
        `<tr><td>${m.id}</td><td>${esc(m.nombre)}</td><td>${esc(m.especie)}</td><td>${esc(m.raza)}</td><td>${esc(m.peso)}</td><td>${esc(m.estado_salud)}</td>${vet ? `<td>${esc(m.dueno)}</td>` : ""}</tr>`).join("")}</tbody></table>`;
    } catch { el.innerHTML = fallo("mascotas"); }
  };
  await pintar();
  const f = document.getElementById("f");
  if (f) formulario(f, async (d) => {
    // El peso se pide en kg: si solo escribió el número (con coma o punto),
    // se guarda con su unidad, como «12,5 kg».
    d.peso = d.peso.trim();
    if (/^\d+(?:[.,]\d+)?$/.test(d.peso)) d.peso += " kg";
    await api("POST", "/mascotas", d);
    f.reset();
    avisar("Mascota guardada.", "exito");
    pintar();
  });
}

async function planes() {
  if (sesion.esVeterinario) { location.hash = "#/consultorio"; return; }
  $vista.innerHTML = `
    <h1>Mis planes</h1>
    <div id="lista">${cargando("planes")}</div>
    <section class="tarjeta">
      <h2>Pedir un plan nuevo</h2>
      <form id="ia">
        <label>Cuéntenos de su mascota y le sugerimos un plan
          <textarea name="texto" maxlength="400" rows="2" placeholder="Mi perro de 8 años pesa 30 kg, subió de peso y es muy inquieto"></textarea></label>
        <button type="submit" class="secundario">✨ Sugerir con IA</button>
        <p class="resultado"></p>
      </form>
      <form id="f" class="rejilla">
        <label>Mascota <select name="id_mascota" id="selMascota" required><option value="">Cargando sus mascotas…</option></select></label>
        <label>Empieza <input name="fecha_inicio" type="date" min="${hoy()}"></label>
        <label>Termina <input name="fecha_fin" type="date" min="${hoy()}"></label>
        <label class="ancho">Qué busca con el plan <textarea name="descripcion" id="desc" required rows="3" maxlength="500"></textarea></label>
        <button type="submit">Pedir el plan</button>
        <p class="resultado"></p>
      </form>
    </section>`;
  const susMascotas = api("GET", "/mascotas");
  const pintar = async () => {
    const el = document.getElementById("lista");
    try {
      const [lista, nombres] = await Promise.all([api("GET", "/planes"), nombresDeMascotas(susMascotas)]);
      el.innerHTML = !lista.length ? vacio("planes") : `<table><thead><tr><th>#</th><th>Plan</th><th>Mascota</th><th>Estado</th><th></th></tr></thead><tbody>${lista.map((p) =>
        `<tr><td>${p.id}</td><td>${esc(p.descripcion)}</td><td>${mascota(nombres, p.id_mascota)}</td><td>${estado(p.estado)}</td><td><a href="#/plan/${p.id}">Ver${p.estado === "activo" ? " y pagar" : ""}</a></td></tr>`).join("")}</tbody></table>`;
    } catch { el.innerHTML = fallo("planes"); }
  };
  pintar();
  susMascotas.then((ms) => {
    document.getElementById("selMascota").innerHTML = ms.length
      ? ms.map((m) => `<option value="${m.id}">${esc(m.nombre)} (${esc(m.especie)})</option>`).join("")
      : `<option value="">Primero registre a su mascota</option>`;
  }).catch(() => { document.getElementById("selMascota").innerHTML = `<option value="">${TEXTOS.mascotas.error}</option>`; });

  // El plan no puede terminar antes de empezar.
  const inicioPlan = document.querySelector("#f [name=fecha_inicio]");
  inicioPlan.addEventListener("change", () => { document.querySelector("#f [name=fecha_fin]").min = inicioPlan.value || hoy(); });

  formulario(document.getElementById("ia"), async (d) => {
    const salida = document.querySelector("#ia .resultado");
    salida.textContent = "Pensando una sugerencia…";
    const s = await api("POST", "/planes/sugerir", { texto: d.texto });
    document.getElementById("desc").value = `${s.descripcion}. Alimento: ${s.tipo_alimento}, ${s.cantidad}, ${s.frecuencia}.`;
    document.querySelector("#f [name=fecha_inicio]").value = s.fecha_inicio;
    salida.textContent = `Sugerencia lista: revísela y cámbiela si quiere. ${s.aviso}`;
  });
  formulario(document.getElementById("f"), async (d) => {
    const p = await api("POST", "/planes", { ...d, id_mascota: Number(d.id_mascota) });
    avisar(`Pedimos su plan #${p.id}. Un veterinario lo revisará pronto.`, "exito");
    document.getElementById("f").reset();
    pintar();
  });
}

async function verPlan(id) {
  const vet = sesion.esVeterinario;
  $vista.innerHTML = `<p><a href="${vet ? "#/consultorio" : "#/planes"}">← Volver</a></p><div id="plan">${cargando("plan")}</div>`;
  const el = document.getElementById("plan");
  let plan, detalles, pago, nombres;
  try {
    [plan, detalles, pago, nombres] = await Promise.all([
      api("GET", `/planes/${id}`), api("GET", `/planes/${id}/detalles`), api("GET", `/planes/${id}/pago`), nombresDeMascotas(),
    ]);
  } catch { el.innerHTML = fallo("plan"); return; }

  // Rechazado, vencido o anulado: el plan queda libre para pagarse otra vez.
  const puedePagar = !vet && plan.estado === "activo" && (!pago || PAGO_LIBRE.includes(pago.estado));
  const porConfirmar = pago?.estado === "por_confirmar";
  const cupon = localStorage.getItem("cuponUsado") ? "" : localStorage.getItem("origen") ? CONFIG.cupon : "";

  el.innerHTML = `
    <h1>Plan #${plan.id} ${estado(plan.estado)}</h1>
    <p>${esc(plan.descripcion)}</p>
    <p class="nota">Mascota: ${mascota(nombres, plan.id_mascota)}${plan.fecha_inicio ? ` · del ${esc(plan.fecha_inicio)}` : ""}${plan.fecha_fin ? ` al ${esc(plan.fecha_fin)}` : ""}${vet ? ` · de ${esc(plan.dueno)}` : ""}</p>
    ${plan.estado === "pendiente" && !vet ? `<p class="nota">Un veterinario revisará su plan y lo activará. Después podrá pagarlo.</p>` : ""}
    <h2>Alimentación</h2>
    ${!detalles.length ? vacio("plan") : `<table><thead><tr><th>Alimento</th><th>Cantidad</th><th>Frecuencia</th><th>Suplementos</th></tr></thead><tbody>${detalles.map((d) =>
      `<tr><td>${esc(d.tipo_alimento)}</td><td>${esc(d.cantidad)}</td><td>${esc(d.frecuencia)}</td><td>${esc(d.suplementos)}</td></tr>`).join("")}</tbody></table>`}
    ${pago ? textoDelPago(pago) : ""}
    ${vet && porConfirmar ? `
    <section class="tarjeta angosta">
      <h2>Confirmar el pago</h2>
      <p class="nota">${pago.medio === "deuna"
        ? `Busque la transferencia DeUna con la referencia <strong class="referencia">${esc(pago.referencia)}</strong> y anote su número de comprobante.`
        : "Confírmelo cuando reciba el dinero en el local."}</p>
      <form id="fc">
        ${pago.medio === "deuna" ? `<label>Número de comprobante <input name="comprobante" required maxlength="40" autocomplete="off"></label>` : ""}
        <button type="submit">Confirmar pago</button>
        <p class="resultado"></p>
      </form>
    </section>` : ""}
    ${puedePagar ? `
    <section class="tarjeta angosta">
      <h2>Pago de prueba</h2>
      <form id="fp">
        <fieldset class="medios"><legend>¿Cómo quiere pagar?</legend>
          <label class="casilla"><input type="radio" name="medio" value="tarjeta" checked> Tarjeta</label>
          <label class="casilla"><input type="radio" name="medio" value="deuna"> DeUna: transferencia desde su celular</label>
          <label class="casilla"><input type="radio" name="medio" value="efectivo"> Efectivo, en el local</label>
        </fieldset>
        <div id="conTarjeta">
          <p class="nota">Aquí no se cobra dinero real. Use la tarjeta 4242 4242 4242 4242 (se aprueba)
            o 4000 0000 0000 0002 (se rechaza). Nunca escriba una tarjeta real.</p>
          <label>Número de tarjeta <input name="tarjeta" required inputmode="numeric" placeholder="4242 4242 4242 4242" autocomplete="off"></label>
          <label>Cupón (opcional) <input name="cupon" value="${esc(cupon)}"></label>
        </div>
        <p id="sinTarjeta" class="nota" hidden></p>
        <p id="total"></p>
        <button type="submit">Pagar</button>
        <p class="resultado"></p>
      </form>
    </section>` : ""}`;
  const fc = document.getElementById("fc");
  if (fc) formulario(fc, async (d) => {
    await api("POST", `/planes/${id}/pago/confirmar`, { comprobante: (d.comprobante || "").trim() });
    avisar(`Pago confirmado: el plan #${id} quedó pagado.`, "exito");
    verPlan(id);
  });
  const fp = document.getElementById("fp");
  const medio = () => fp.medio.value;
  // El total que se va a cobrar, ya con el cupón: se actualiza al escribirlo.
  // Pagos decide al final; aquí solo se conoce el cupón de la publicación.
  // El cupón vale con tarjeta (lo aplica pagos); DeUna y efectivo, precio completo.
  const pintarTotal = () => {
    const c = fp.cupon.value.trim().toUpperCase();
    const tarjeta = medio() === "tarjeta";
    document.getElementById("total").innerHTML = tarjeta && c === CONFIG.cupon
      ? `Total a pagar: <strong>${dinero(PRECIO * 0.9)}</strong> <span class="nota">(${dinero(PRECIO)} − 10 % del cupón)</span>`
      : `Total a pagar: <strong>${dinero(PRECIO)}</strong>${tarjeta && c ? ` <span class="nota">(el cupón se revisa al pagar)</span>` : ""}`;
  };
  // Al cambiar de medio: los datos de la tarjeta solo se piden con tarjeta.
  const pintarMedio = () => {
    const tarjeta = medio() === "tarjeta";
    document.getElementById("conTarjeta").hidden = !tarjeta;
    fp.tarjeta.required = tarjeta;
    const nota = document.getElementById("sinTarjeta");
    nota.hidden = tarjeta;
    nota.textContent = medio() === "deuna"
      ? "Le daremos una referencia: transfiera con ella desde DeUna. El veterinario confirma el pago con el comprobante, dentro de 24 horas."
      : "Pague en el local. El veterinario confirma el pago cuando recibe el dinero, dentro de 2 horas.";
    pintarTotal();
  };
  if (fp) {
    pintarMedio();
    fp.cupon.addEventListener("input", pintarTotal);
    fp.querySelectorAll("[name=medio]").forEach((r) => r.addEventListener("change", pintarMedio));
  }
  if (fp) formulario(fp, async (d) => {
    if (d.medio !== "tarjeta") {
      await api("POST", `/planes/${id}/pago`, { medio: d.medio });
      verPlan(id);
      return;
    }
    await api("POST", `/planes/${id}/pago`, { medio: "tarjeta", tarjeta: d.tarjeta.replace(/\s/g, ""), cupon: d.cupon.trim() });
    if (d.cupon.trim()) localStorage.setItem("cuponUsado", "1");
    mostrarCupon();
    verPlan(id);
  });
}

async function citas() {
  const vet = sesion.esVeterinario;
  $vista.innerHTML = `
    <h1>${vet ? "Citas de la clínica" : "Mis citas"}</h1>
    <div id="lista">${cargando("citas")}</div>
    ${vet ? "" : `
    <section class="tarjeta">
      <h2>Agendar una cita</h2>
      <form id="f" class="rejilla">
        <label>Mascota <select name="id_mascota" id="selMascota" required></select></label>
        <label>Fecha <input name="fecha" type="date" required min="${hoy()}"></label>
        <label class="ancho">Motivo <input name="motivo" required maxlength="200" placeholder="Control de peso"></label>
        <button type="submit">Agendar</button>
        <p class="resultado"></p>
      </form>
    </section>`}`;
  const susMascotas = api("GET", "/mascotas");
  const pintar = async () => {
    const el = document.getElementById("lista");
    try {
      const [lista, nombres] = await Promise.all([api("GET", "/citas"), nombresDeMascotas(susMascotas)]);
      el.innerHTML = !lista.length ? vacio("citas") : `<table><thead><tr><th>Fecha</th><th>Mascota</th><th>Motivo</th>${vet ? "<th>Dueño</th>" : ""}</tr></thead><tbody>${lista.map((c) =>
        `<tr><td>${esc(c.fecha)}</td><td>${mascota(nombres, c.id_mascota)}</td><td>${esc(c.motivo)}</td>${vet ? `<td>${esc(c.dueno)}</td>` : ""}</tr>`).join("")}</tbody></table>`;
    } catch { el.innerHTML = fallo("citas"); }
  };
  pintar();
  const f = document.getElementById("f");
  if (!f) { susMascotas.catch(() => {}); return; }
  susMascotas.then((ms) => {
    document.getElementById("selMascota").innerHTML = ms.map((m) => `<option value="${m.id}">${esc(m.nombre)}</option>`).join("") || `<option value="">Primero registre a su mascota</option>`;
  }).catch(() => {});
  formulario(f, async (d) => {
    await api("POST", "/citas", { ...d, id_mascota: Number(d.id_mascota) });
    f.reset();
    avisar("Cita agendada.", "exito");
    pintar();
  });
}

async function consultorio() {
  if (!sesion.esVeterinario) { location.hash = "#/planes"; return; }
  const filtro = sessionStorage.getItem("filtro") || "";
  $vista.innerHTML = `
    <h1>Consultorio</h1>
    <p id="bienvenida" class="nota"></p>
    <label>Ver planes <select id="filtro">
      <option value="">Todos</option>${Object.entries(ESTADOS).map(([k, v]) => `<option value="${k}" ${k === filtro ? "selected" : ""}>${v}</option>`).join("")}
    </select></label>
    <div id="lista">${cargando("consultorio")}</div>
    <section class="tarjeta">
      <h2>Agregar alimentación a un plan</h2>
      <form id="fd" class="rejilla">
        <label>Plan # <input name="id_plan_nutricional" type="number" min="1" required></label>
        <label>Alimento <input name="tipo_alimento" required placeholder="Croquetas light"></label>
        <label>Cantidad <input name="cantidad" required placeholder="150 g"></label>
        <label>Frecuencia <input name="frecuencia" required placeholder="2 veces al día"></label>
        <label class="ancho">Suplementos <input name="suplementos" placeholder="Omega 3"></label>
        <button type="submit">Agregar</button>
        <p class="resultado"></p>
      </form>
    </section>`;
  api("GET", "/veterinario").then(() => { document.getElementById("bienvenida").textContent = "Sesión de veterinario activa: puede activar, finalizar o cancelar planes."; }).catch(() => {});
  document.getElementById("filtro").addEventListener("change", (e) => { sessionStorage.setItem("filtro", e.target.value); consultorio(); });
  const el = document.getElementById("lista");
  try {
    const lista = await api("GET", "/planes" + (filtro ? "?estado=" + filtro : ""));
    const acciones = { pendiente: ["activo", "cancelado"], activo: ["finalizado", "cancelado"], pagado: ["finalizado", "cancelado"] };
    const nombres = { activo: "Activar", finalizado: "Finalizar", cancelado: "Cancelar" };
    el.innerHTML = !lista.length ? vacio("consultorio") : `<table><thead><tr><th>#</th><th>Plan</th><th>Dueño</th><th>Estado</th><th>Acciones</th></tr></thead><tbody>${lista.map((p) =>
      `<tr><td><a href="#/plan/${p.id}">${p.id}</a></td><td>${esc(p.descripcion)}</td><td>${esc(p.dueno)}</td><td>${estado(p.estado)}</td><td>${(acciones[p.estado] || []).map((a) =>
        `<button class="chico" data-id="${p.id}" data-estado="${a}">${nombres[a]}</button>`).join(" ")}</td></tr>`).join("")}</tbody></table>`;
    el.querySelectorAll("button[data-id]").forEach((b) => b.addEventListener("click", async () => {
      b.disabled = true;
      try {
        await api("PATCH", `/planes/${b.dataset.id}`, { estado: b.dataset.estado });
        avisar(`El plan #${b.dataset.id} pasó a «${ESTADOS[b.dataset.estado]}».`, "exito");
        consultorio();
      } catch (err) { avisar(err.message, "error"); b.disabled = false; }
    }));
  } catch { el.innerHTML = fallo("consultorio"); }
  formulario(document.getElementById("fd"), async (d) => {
    await api("POST", "/detalles", { ...d, id_plan_nutricional: Number(d.id_plan_nutricional) });
    document.getElementById("fd").reset();
    avisar("Alimentación agregada al plan.", "exito");
  });
}

async function reportes() {
  if (!sesion.esVeterinario) { location.hash = "#/planes"; return; }
  $vista.innerHTML = `<h1>Reportes</h1><div id="r">${cargando("reportes")}</div>`;
  const el = document.getElementById("r");
  try {
    const [a, b, c] = await Promise.all([graphql(REPORTE_PLANES), graphql(REPORTE_VENTAS), graphql(REPORTE_EMBUDO)]);
    const tabla = (titulo, cabeza, filas) => `<section class="tarjeta"><h2>${titulo}</h2>${!filas.length ? vacio("reportes")
      : `<table><thead><tr>${cabeza.map((h) => `<th>${h}</th>`).join("")}</tr></thead><tbody>${filas.map((f) => `<tr>${f.map((x) => `<td>${esc(x)}</td>`).join("")}</tr>`).join("")}</tbody></table>`}</section>`;
    el.innerHTML =
      tabla("Planes por estado", ["Estado", "Planes"], a.planesPorEstado.map((x) => [ESTADOS[x.estado] || x.estado, x.cantidad])) +
      tabla("Ventas por medio y estado del pago", ["Medio", "Estado", "Pagos", "Cobrado"], b.ventasPorEstado.map((x) => [MEDIOS[x.medio] || x.medio, ESTADOS_PAGO[x.estado] || x.estado, x.cantidad, dinero(x.montoCobrado)])) +
      tabla("Llegada desde la red social", ["Origen", "Llegaron", "Se registraron", "Pagaron con cupón"], c.embudo.map((x) => [x.origen, x.llegaron, x.registrados, x.conCupon]));
  } catch { el.innerHTML = fallo("reportes"); }
}

// ------------------------------------------------------------------
// Enrutador
// ------------------------------------------------------------------
const pantallas = {
  "#/": inicio,
  "#/ingresar": ingresar,
  "#/registro": registro,
  "#/mascotas": mascotas,
  "#/planes": planes,
  "#/plan": verPlan,
  "#/citas": citas,
  "#/consultorio": consultorio,
  "#/reportes": reportes,
};
const publicas = ["#/", "#/ingresar", "#/registro"];
function rutaActual() { return location.hash || "#/"; }

function mostrar() {
  const ruta = rutaActual();
  const [base, id] = ruta.startsWith("#/plan/") ? ["#/plan", ruta.split("/")[2]] : [ruta, undefined];
  pintarMenu();
  mostrarCupon();
  if (!publicas.includes(base) && !sesion.token) { location.hash = "#/ingresar"; return; }
  (pantallas[base] || inicio)(id);
}

window.addEventListener("hashchange", mostrar);
mostrar();
abrirAvisos();
