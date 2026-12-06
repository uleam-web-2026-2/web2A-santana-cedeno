-- Hito 3 · Las tablas de cada servicio de NutriMascota.
--
-- Hay DOS bases:
--   nutricion_mascotas  → la de la API (y el esquema «cola», la tabla de pendientes)
--   pagos               → la del microservicio de pagos
-- La API nunca nombra cobros ni cupones; pagos nunca nombra las tablas de
-- la API: solo entra a cola.mensajes, con su propio usuario (pagos_cola).
--
-- Las tablas de la API las crea «go run -tags migrar .» (GORM AutoMigrate,
-- con el administrador). Este archivo es su forma en SQL.

-- =====================================================================
-- Base nutricion_mascotas · dueño: postgres (en Neon, neondb_owner)
-- =====================================================================

CREATE TABLE usuarios (
    id              bigserial PRIMARY KEY,
    nombre          text NOT NULL UNIQUE,
    correo          text NOT NULL UNIQUE,
    rol             text NOT NULL,                       -- cliente o veterinario
    clave_hash      text NOT NULL,                       -- bcrypt, nunca la contraseña
    origen          text NOT NULL DEFAULT 'directo',     -- el ?ref= con el que llegó
    acepta_contacto boolean NOT NULL DEFAULT false,      -- «¿Podemos escribirte…?»
    creado_en       timestamptz
);

-- El embudo de la red social: una fila por usuario, con el origen y las
-- tres fechas (llegó, se registró, completó la operación con el cupón).
CREATE TABLE eventos (
    id           bigserial PRIMARY KEY,
    usuario_id   bigint NOT NULL UNIQUE,
    origen       text NOT NULL,
    llegada_en   timestamptz NOT NULL,
    registro_en  timestamptz NOT NULL,
    operacion_en timestamptz                            -- primer pago aprobado con cupón
);

CREATE TABLE mascotas (
    id           bigserial PRIMARY KEY,
    nombre       text,
    especie      text,
    raza         text,
    peso         text,
    estado_salud text,
    dueno        text NOT NULL DEFAULT '',
    creada_en    timestamptz
);
CREATE INDEX idx_mascotas_dueno ON mascotas (dueno);

CREATE TABLE plan_nutricionals (
    id           bigserial PRIMARY KEY,
    id_mascota   bigint,
    estado       text,
    descripcion  text,
    fecha_inicio text,
    fecha_fin    text,
    dueno        text NOT NULL DEFAULT '',
    -- La máquina de estados también en la base.
    CONSTRAINT plan_estado_valido
        CHECK (estado IN ('pendiente', 'activo', 'pagado', 'finalizado', 'cancelado'))
);

CREATE TABLE detalle_nutricionals (
    id                  bigserial PRIMARY KEY,
    id_plan_nutricional bigint,
    tipo_alimento       text,
    cantidad            text,
    frecuencia          text,
    suplementos         text
);
CREATE INDEX idx_detalle_nutricionals_id_plan_nutricional ON detalle_nutricionals (id_plan_nutricional);

CREATE TABLE cita (
    id         bigserial PRIMARY KEY,
    id_mascota bigint,
    fecha      text,
    motivo     text,
    dueno      text NOT NULL DEFAULT ''
);
CREATE INDEX idx_cita_dueno ON cita (dueno);

-- Lo que la API recuerda de cada cobro que pidió. Es de la API: pagos
-- nunca la lee. «clave» es la clave de idempotencia que viaja en el mensaje.
CREATE TABLE solicitudes_pago (
    id            bigserial PRIMARY KEY,
    plan_id       bigint,
    clave         text UNIQUE,
    monto         bigint,                                -- centavos, antes del cupón
    cupon         text,
    estado        text,                                  -- pendiente, aprobado o rechazado
    monto_cobrado bigint,                                -- centavos, lo que respondió pagos
    motivo        text,
    creada_en     timestamptz
);
CREATE INDEX idx_solicitudes_pago_plan_id ON solicitudes_pago (plan_id);

-- La cola: la tabla de pendientes entre la API y pagos, en su propio esquema.
CREATE SCHEMA cola;
CREATE TABLE cola.mensajes (
    id           bigserial PRIMARY KEY,
    tema         text NOT NULL,                          -- cobro_pedido o cobro_resuelto
    cuerpo       jsonb NOT NULL,
    creado_en    timestamptz NOT NULL DEFAULT now(),
    procesado_en timestamptz                             -- null = pendiente
);
CREATE INDEX mensajes_pendientes ON cola.mensajes (tema, id) WHERE procesado_en IS NULL;

-- =====================================================================
-- Mínimo privilegio: los usuarios con los que se conectan los servicios.
-- Ninguno es SUPERUSER ni CREATEROLE, ni dueño de las tablas.
-- =====================================================================

-- La API (DATABASE_URL). Lee y escribe sus tablas; no borra ni cambia su forma.
CREATE ROLE nutricion_api LOGIN PASSWORD '...' NOSUPERUSER NOCREATEDB NOCREATEROLE;
GRANT CONNECT ON DATABASE nutricion_mascotas TO nutricion_api;
GRANT USAGE ON SCHEMA public, cola TO nutricion_api;
GRANT SELECT, INSERT, UPDATE ON usuarios, eventos, mascotas, plan_nutricionals,
    detalle_nutricionals, cita, solicitudes_pago TO nutricion_api;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO nutricion_api;
GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO nutricion_api;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO nutricion_api;

-- Pagos, en la base de la API (COLA_URL): solo la cola.
CREATE ROLE pagos_cola LOGIN PASSWORD '...' NOSUPERUSER NOCREATEDB NOCREATEROLE;
GRANT CONNECT ON DATABASE nutricion_mascotas TO pagos_cola;
GRANT USAGE ON SCHEMA cola TO pagos_cola;
GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO pagos_cola;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO pagos_cola;

-- =====================================================================
-- Base pagos · solo del microservicio (pagos/db/esquema.sql)
-- =====================================================================

CREATE TABLE cupones (
    codigo    text PRIMARY KEY,
    descuento int  NOT NULL CHECK (descuento BETWEEN 1 AND 100), -- porcentaje
    activo    boolean NOT NULL DEFAULT true
);

CREATE TABLE cobros (
    clave         text PRIMARY KEY,  -- la clave de idempotencia: un cobro por clave
    plan_id       bigint NOT NULL,
    monto         int  NOT NULL CHECK (monto > 0),  -- centavos, antes del cupón
    cupon         text NOT NULL DEFAULT '',
    monto_cobrado int  NOT NULL,                    -- centavos, después del cupón
    tarjeta_final text NOT NULL,                    -- solo los cuatro últimos dígitos
    estado        text NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo        text NOT NULL DEFAULT '',
    creado_en     timestamptz NOT NULL DEFAULT now()
);

INSERT INTO cupones (codigo, descuento) VALUES ('BIENVENIDA10', 10);
