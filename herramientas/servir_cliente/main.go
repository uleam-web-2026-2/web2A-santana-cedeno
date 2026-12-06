// Sirve el cliente web (la carpeta cliente/) en http://localhost:5173, el
// origen que la API permite por defecto. Desde la raíz del repositorio:
//
//	go run ./herramientas/servir_cliente
package main

import (
	"log/slog"
	"net"
	"net/http"
	"os"
)

func main() {
	escucha, err := net.Listen("tcp", "localhost:5173")
	if err != nil {
		slog.Error("no se pudo abrir el puerto 5173", "error", err.Error())
		os.Exit(1)
	}
	slog.Info("abra http://localhost:5173 en el navegador (Ctrl+C para terminar)")
	if err := http.Serve(escucha, http.FileServer(http.Dir("cliente"))); err != nil {
		slog.Error("el servidor se detuvo", "error", err.Error())
	}
}
