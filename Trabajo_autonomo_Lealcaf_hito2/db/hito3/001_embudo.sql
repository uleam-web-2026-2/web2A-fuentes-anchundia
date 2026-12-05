-- Migración nueva. Revisar y ejecutar con el dueño, exclusivamente en la base API.
-- No reescribe migraciones anteriores. Requiere las tablas originales ya migradas.
BEGIN;
CREATE TABLE IF NOT EXISTS hito3_migraciones (
    version text PRIMARY KEY,
    aplicada_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE eventos_conversion (
    visita_id varchar(64) PRIMARY KEY,
    origen varchar(16) NOT NULL CHECK (origen IN ('tiktok','instagram','facebook','linkedin','prueba')),
    llegada_en timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP,
    cliente_id bigint UNIQUE REFERENCES clientes(id),
    registro_en timestamptz,
    operacion_en timestamptz,
    pago_id varchar(64) UNIQUE REFERENCES solicitudes_pago(pago_id),
    CHECK ((cliente_id IS NULL) = (registro_en IS NULL)),
    CHECK ((pago_id IS NULL) = (operacion_en IS NULL))
);
CREATE INDEX eventos_conversion_periodo ON eventos_conversion(origen,llegada_en);

-- La conversión procede de un resultado confirmado por pagos, nunca de un
-- evento que el navegador pueda declarar como aprobado. El primer pago gana.
CREATE FUNCTION registrar_conversion_lealcafe() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.estado = 'pagada' AND OLD.estado IS DISTINCT FROM 'pagada'
       AND NEW.cupon = 'BIENVENIDA10' AND NEW.monto_pagado_centavos > 0 THEN
        UPDATE eventos_conversion
        SET operacion_en = CURRENT_TIMESTAMP, pago_id = NEW.pago_id
        WHERE cliente_id = NEW.cliente_id AND operacion_en IS NULL;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER conversion_pago_aprobado
AFTER UPDATE OF estado ON solicitudes_pago
FOR EACH ROW EXECUTE FUNCTION registrar_conversion_lealcafe();
GRANT SELECT, INSERT ON eventos_conversion TO lealcaf_api;
GRANT UPDATE (cliente_id, registro_en, operacion_en, pago_id) ON eventos_conversion TO lealcaf_api;
INSERT INTO hito3_migraciones(version) VALUES ('001_embudo') ON CONFLICT DO NOTHING;
COMMIT;
