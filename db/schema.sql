
CREATE TABLE mascotas (
    id BIGSERIAL PRIMARY KEY,
    id_usuario BIGINT NOT NULL,
    nombre TEXT NOT NULL,
    especie TEXT NOT NULL,
    raza TEXT NOT NULL,
    peso TEXT NOT NULL,
    estado_salud TEXT NOT NULL
);

CREATE TABLE plan_nutricionals (
    id BIGSERIAL PRIMARY KEY,
    id_usuario BIGINT NOT NULL,
    id_mascota BIGINT NOT NULL,
    estado TEXT NOT NULL,
    descripcion TEXT NOT NULL,
    fecha_inicio TEXT NOT NULL,
    fecha_fin TEXT NOT NULL
);
