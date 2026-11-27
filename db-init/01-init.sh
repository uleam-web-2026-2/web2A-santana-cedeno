
#!/usr/bin/env bash
set -e

psql -v ON_ERROR_STOP=1 \
  --username "$POSTGRES_USER" \
  --dbname "$POSTGRES_DB" <<-EOSQL

CREATE TABLE IF NOT EXISTS mascotas (
    id BIGSERIAL PRIMARY KEY,
    id_usuario BIGINT NOT NULL,
    nombre TEXT NOT NULL,
    especie TEXT NOT NULL,
    raza TEXT NOT NULL,
    peso TEXT NOT NULL,
    estado_salud TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS plan_nutricionals (
    id BIGSERIAL PRIMARY KEY,
    id_usuario BIGINT NOT NULL,
    id_mascota BIGINT NOT NULL,
    estado TEXT NOT NULL,
    descripcion TEXT NOT NULL,
    fecha_inicio TEXT NOT NULL,
    fecha_fin TEXT NOT NULL
);

CREATE ROLE nutricion_api
    WITH LOGIN
    PASSWORD '${API_DB_PASSWORD}';

GRANT CONNECT
    ON DATABASE nutricion_mascotas
    TO nutricion_api;

GRANT USAGE
    ON SCHEMA public
    TO nutricion_api;

GRANT SELECT, INSERT, UPDATE
    ON TABLE mascotas, plan_nutricionals
    TO nutricion_api;

GRANT USAGE, SELECT
    ON SEQUENCE mascotas_id_seq, plan_nutricionals_id_seq
    TO nutricion_api;

EOSQL
