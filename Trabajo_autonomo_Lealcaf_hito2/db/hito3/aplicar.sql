\set ON_ERROR_STOP on
CREATE TABLE IF NOT EXISTS hito3_migraciones (
    version text PRIMARY KEY,
    aplicada_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);
SELECT NOT EXISTS (SELECT 1 FROM hito3_migraciones WHERE version='001_embudo') AS aplicar
\gset
\if :aplicar
    \ir 001_embudo.sql
\endif
-- La migración original vuelve a limitar permisos cuando se ejecuta de nuevo.
-- Restaurar exclusivamente los permisos nuevos es seguro e idempotente.
GRANT SELECT, INSERT ON eventos_conversion TO lealcaf_api;
GRANT UPDATE (cliente_id, registro_en, operacion_en, pago_id) ON eventos_conversion TO lealcaf_api;

-- La ampliación de mostrador también restaura sus permisos sin duplicar registros.
\ir 002_mostrador.sql
