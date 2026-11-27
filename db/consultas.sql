-- name: BuscarPlan :one
SELECT id, id_usuario, id_mascota, estado, descripcion, fecha_inicio, fecha_fin
FROM plan_nutricionals
WHERE id = $1;

-- name: GuardarPlan :execrows
UPDATE plan_nutricionals
SET id_usuario = $2,
    id_mascota = $3,
    estado = $4,
    descripcion = $5,
    fecha_inicio = $6,
    fecha_fin = $7
WHERE id = $1;