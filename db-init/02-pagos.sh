#!/usr/bin/env bash
# Hito 3. Lo corre la imagen de PostgreSQL UNA vez, con el volumen vacío.
# Crea el usuario con el que pagos entra a la cola (los permisos los da
# «migrar») y la base propia de pagos. Las claves llegan del entorno.
set -e
psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v clave="$CLAVE_COLA" <<'SQL'
CREATE ROLE pagos_cola LOGIN PASSWORD :'clave';
GRANT CONNECT ON DATABASE nutricion_mascotas TO pagos_cola;
CREATE DATABASE pagos;
SQL
