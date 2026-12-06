// Dónde está la API. En la máquina, localhost:8080; publicada, la dirección
// de Render. Cambien API_PUBLICADA por la de su servicio.
const API_PUBLICADA = "https://nutricion-mascotas-api.onrender.com";

window.CONFIG = {
  api: ["localhost", "127.0.0.1"].includes(location.hostname) ? "http://localhost:8080" : API_PUBLICADA,
  // El cupón que recibe quien llega por la publicación de la red social.
  cupon: "BIENVENIDA10",
};
