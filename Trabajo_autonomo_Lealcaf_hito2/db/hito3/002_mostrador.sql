-- Solo el dueño de la base API. Añade la referencia de canjes; conserva los datos anteriores.
BEGIN;
CREATE TABLE IF NOT EXISTS hito3_migraciones (
    version text PRIMARY KEY,
    aplicada_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS canjes_mostrador (
    cliente_id bigint NOT NULL,
    solicitud_id varchar(36) NOT NULL,
    canje_id bigint NOT NULL REFERENCES canjes(id),
    PRIMARY KEY (cliente_id, solicitud_id)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_canjes_mostrador_canje_id ON canjes_mostrador(canje_id);
GRANT SELECT, INSERT ON canjes_mostrador TO lealcaf_api;
INSERT INTO hito3_migraciones(version) VALUES ('002_mostrador') ON CONFLICT DO NOTHING;
COMMIT;
