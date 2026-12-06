#!/usr/bin/env bash
# Lo corre la imagen de PostgreSQL UNA vez, con el volumen vacío.
# Crea el usuario de mínimo privilegio de la API. Las tablas y los
# permisos los crea «migrar» (go run -tags migrar .).
set -e

psql -v ON_ERROR_STOP=1 \
  --username "$POSTGRES_USER" \
  --dbname "$POSTGRES_DB" \
  -v clave="$API_DB_PASSWORD" <<'EOSQL'

CREATE ROLE nutricion_api WITH LOGIN PASSWORD :'clave';
GRANT CONNECT ON DATABASE nutricion_mascotas TO nutricion_api;

EOSQL
