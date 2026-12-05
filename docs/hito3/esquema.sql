-- Hito 3 · Esquema verificado en PostgreSQL 16 temporal. No contiene datos de usuarios.
-- API y PAGOS son bases DIFERENTES: no ejecutar este archivo entero en una misma base.
-- Usar las migraciones de cada servicio. Actualización documental: 4 de diciembre de 2026.

-- ==================== API Y COLA (base de la API) ====================
--
-- PostgreSQL database dump
--


-- Dumped from database version 16.16 (Debian 16.16-1.pgdg13+1)
-- Dumped by pg_dump version 16.16 (Debian 16.16-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: registrar_conversion_lealcafe(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.registrar_conversion_lealcafe() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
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


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: canjes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.canjes (
    sucursal_id bigint DEFAULT 1 NOT NULL,
    id bigint NOT NULL,
    cliente_id bigint NOT NULL,
    recompensa_id bigint NOT NULL,
    puntos_utilizados bigint NOT NULL,
    fecha timestamp with time zone NOT NULL,
    estado text DEFAULT 'solicitado'::text NOT NULL
);


--
-- Name: canjes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.canjes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: canjes_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.canjes_id_seq OWNED BY public.canjes.id;


--
-- Name: clientes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.clientes (
    id bigint NOT NULL,
    cedula character varying(10) NOT NULL,
    nombre text NOT NULL,
    correo text NOT NULL,
    telefono text,
    fecha_registro timestamp with time zone,
    activo boolean DEFAULT true NOT NULL,
    origen_registro character varying(16),
    fecha_consentimiento_contacto timestamp with time zone
);


--
-- Name: clientes_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.clientes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: clientes_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.clientes_id_seq OWNED BY public.clientes.id;


--
-- Name: compras; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.compras (
    sucursal_id bigint DEFAULT 1 NOT NULL,
    id bigint NOT NULL,
    cliente_id bigint NOT NULL,
    fecha timestamp with time zone NOT NULL,
    total numeric NOT NULL,
    numero_factura text NOT NULL
);


--
-- Name: compras_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.compras_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: compras_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.compras_id_seq OWNED BY public.compras.id;


--
-- Name: cuenta; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cuenta (
    id bigint NOT NULL,
    usuario text NOT NULL,
    password_hash text NOT NULL,
    rol text NOT NULL,
    cliente_id bigint
);


--
-- Name: cuenta_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.cuenta_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cuenta_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.cuenta_id_seq OWNED BY public.cuenta.id;


--
-- Name: eventos_conversion; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.eventos_conversion (
    visita_id character varying(64) NOT NULL,
    origen character varying(16) NOT NULL,
    llegada_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    cliente_id bigint,
    registro_en timestamp with time zone,
    operacion_en timestamp with time zone,
    pago_id character varying(64),
    CONSTRAINT eventos_conversion_check CHECK (((cliente_id IS NULL) = (registro_en IS NULL))),
    CONSTRAINT eventos_conversion_check1 CHECK (((pago_id IS NULL) = (operacion_en IS NULL))),
    CONSTRAINT eventos_conversion_origen_check CHECK (((origen)::text = ANY ((ARRAY['tiktok'::character varying, 'instagram'::character varying, 'facebook'::character varying, 'linkedin'::character varying, 'prueba'::character varying])::text[])))
);


--
-- Name: eventos_pago; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.eventos_pago (
    id character varying(64) NOT NULL,
    tipo character varying(32) NOT NULL,
    datos text NOT NULL,
    creado_en timestamp with time zone NOT NULL,
    procesado_en timestamp with time zone
);


--
-- Name: hito3_migraciones; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.hito3_migraciones (
    version text NOT NULL,
    aplicada_en timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: movimiento_puntos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.movimiento_puntos (
    id bigint NOT NULL,
    cliente_id bigint NOT NULL,
    compra_id bigint,
    canje_id bigint,
    tipo text NOT NULL,
    puntos bigint NOT NULL,
    fecha timestamp with time zone NOT NULL,
    fecha_vencimiento timestamp with time zone
);


--
-- Name: movimiento_puntos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.movimiento_puntos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: movimiento_puntos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.movimiento_puntos_id_seq OWNED BY public.movimiento_puntos.id;


--
-- Name: recompensas; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.recompensas (
    id bigint NOT NULL,
    nombre text NOT NULL,
    descripcion text,
    puntos_necesarios bigint NOT NULL,
    activa boolean DEFAULT true NOT NULL
);


--
-- Name: recompensas_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.recompensas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: recompensas_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.recompensas_id_seq OWNED BY public.recompensas.id;


--
-- Name: solicitudes_pago; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.solicitudes_pago (
    pago_id character varying(64) NOT NULL,
    cliente_id bigint NOT NULL,
    solicitud_id character varying(64) NOT NULL,
    sucursal_id bigint NOT NULL,
    producto character varying(64) NOT NULL,
    monto_centavos bigint NOT NULL,
    cupon character varying(32) NOT NULL,
    medio_prueba character varying(24) NOT NULL,
    estado character varying(16) NOT NULL,
    fecha timestamp with time zone NOT NULL,
    monto_pagado_centavos bigint,
    compra_id bigint,
    motivo_codigo character varying(32)
);


--
-- Name: sucursals; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sucursals (
    id bigint NOT NULL,
    nombre text NOT NULL,
    direccion text NOT NULL,
    activa boolean DEFAULT true NOT NULL
);


--
-- Name: sucursals_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.sucursals_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: sucursals_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.sucursals_id_seq OWNED BY public.sucursals.id;


--
-- Name: canjes id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.canjes ALTER COLUMN id SET DEFAULT nextval('public.canjes_id_seq'::regclass);


--
-- Name: clientes id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes ALTER COLUMN id SET DEFAULT nextval('public.clientes_id_seq'::regclass);


--
-- Name: compras id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.compras ALTER COLUMN id SET DEFAULT nextval('public.compras_id_seq'::regclass);


--
-- Name: cuenta id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta ALTER COLUMN id SET DEFAULT nextval('public.cuenta_id_seq'::regclass);


--
-- Name: movimiento_puntos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.movimiento_puntos ALTER COLUMN id SET DEFAULT nextval('public.movimiento_puntos_id_seq'::regclass);


--
-- Name: recompensas id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.recompensas ALTER COLUMN id SET DEFAULT nextval('public.recompensas_id_seq'::regclass);


--
-- Name: sucursals id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sucursals ALTER COLUMN id SET DEFAULT nextval('public.sucursals_id_seq'::regclass);


--
-- Name: canjes canjes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.canjes
    ADD CONSTRAINT canjes_pkey PRIMARY KEY (id);


--
-- Name: clientes clientes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes
    ADD CONSTRAINT clientes_pkey PRIMARY KEY (id);


--
-- Name: compras compras_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.compras
    ADD CONSTRAINT compras_pkey PRIMARY KEY (id);


--
-- Name: cuenta cuenta_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta
    ADD CONSTRAINT cuenta_pkey PRIMARY KEY (id);


--
-- Name: eventos_conversion eventos_conversion_cliente_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos_conversion
    ADD CONSTRAINT eventos_conversion_cliente_id_key UNIQUE (cliente_id);


--
-- Name: eventos_conversion eventos_conversion_pago_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos_conversion
    ADD CONSTRAINT eventos_conversion_pago_id_key UNIQUE (pago_id);


--
-- Name: eventos_conversion eventos_conversion_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos_conversion
    ADD CONSTRAINT eventos_conversion_pkey PRIMARY KEY (visita_id);


--
-- Name: eventos_pago eventos_pago_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos_pago
    ADD CONSTRAINT eventos_pago_pkey PRIMARY KEY (id);


--
-- Name: hito3_migraciones hito3_migraciones_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.hito3_migraciones
    ADD CONSTRAINT hito3_migraciones_pkey PRIMARY KEY (version);


--
-- Name: movimiento_puntos movimiento_puntos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.movimiento_puntos
    ADD CONSTRAINT movimiento_puntos_pkey PRIMARY KEY (id);


--
-- Name: recompensas recompensas_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.recompensas
    ADD CONSTRAINT recompensas_pkey PRIMARY KEY (id);


--
-- Name: solicitudes_pago solicitudes_pago_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.solicitudes_pago
    ADD CONSTRAINT solicitudes_pago_pkey PRIMARY KEY (pago_id);


--
-- Name: sucursals sucursals_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sucursals
    ADD CONSTRAINT sucursals_pkey PRIMARY KEY (id);


--
-- Name: clientes uni_clientes_cedula; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes
    ADD CONSTRAINT uni_clientes_cedula UNIQUE (cedula);


--
-- Name: clientes uni_clientes_correo; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.clientes
    ADD CONSTRAINT uni_clientes_correo UNIQUE (correo);


--
-- Name: compras uni_compras_numero_factura; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.compras
    ADD CONSTRAINT uni_compras_numero_factura UNIQUE (numero_factura);


--
-- Name: eventos_conversion_periodo; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX eventos_conversion_periodo ON public.eventos_conversion USING btree (origen, llegada_en);


--
-- Name: idx_canjes_sucursal_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_canjes_sucursal_id ON public.canjes USING btree (sucursal_id);


--
-- Name: idx_compras_sucursal_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_compras_sucursal_id ON public.compras USING btree (sucursal_id);


--
-- Name: idx_cuenta_usuario; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_cuenta_usuario ON public.cuenta USING btree (usuario);


--
-- Name: idx_eventos_pago_creado_en; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_eventos_pago_creado_en ON public.eventos_pago USING btree (creado_en);


--
-- Name: idx_eventos_pago_tipo; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_eventos_pago_tipo ON public.eventos_pago USING btree (tipo);


--
-- Name: idx_solicitudes_pago_fecha; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_solicitudes_pago_fecha ON public.solicitudes_pago USING btree (fecha);


--
-- Name: idx_sucursals_nombre; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_sucursals_nombre ON public.sucursals USING btree (nombre);


--
-- Name: ux_solicitud_pago_cliente_ref; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ux_solicitud_pago_cliente_ref ON public.solicitudes_pago USING btree (cliente_id, solicitud_id);


--
-- Name: solicitudes_pago conversion_pago_aprobado; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER conversion_pago_aprobado AFTER UPDATE OF estado ON public.solicitudes_pago FOR EACH ROW EXECUTE FUNCTION public.registrar_conversion_lealcafe();


--
-- Name: eventos_conversion eventos_conversion_cliente_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos_conversion
    ADD CONSTRAINT eventos_conversion_cliente_id_fkey FOREIGN KEY (cliente_id) REFERENCES public.clientes(id);


--
-- Name: eventos_conversion eventos_conversion_pago_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos_conversion
    ADD CONSTRAINT eventos_conversion_pago_id_fkey FOREIGN KEY (pago_id) REFERENCES public.solicitudes_pago(pago_id);


--
-- Name: canjes fk_canjes_cliente; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.canjes
    ADD CONSTRAINT fk_canjes_cliente FOREIGN KEY (cliente_id) REFERENCES public.clientes(id);


--
-- Name: canjes fk_canjes_recompensa; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.canjes
    ADD CONSTRAINT fk_canjes_recompensa FOREIGN KEY (recompensa_id) REFERENCES public.recompensas(id);


--
-- Name: canjes fk_canjes_sucursal; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.canjes
    ADD CONSTRAINT fk_canjes_sucursal FOREIGN KEY (sucursal_id) REFERENCES public.sucursals(id);


--
-- Name: compras fk_compras_cliente; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.compras
    ADD CONSTRAINT fk_compras_cliente FOREIGN KEY (cliente_id) REFERENCES public.clientes(id);


--
-- Name: compras fk_compras_sucursal; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.compras
    ADD CONSTRAINT fk_compras_sucursal FOREIGN KEY (sucursal_id) REFERENCES public.sucursals(id);


--
-- Name: cuenta fk_cuenta_cliente; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta
    ADD CONSTRAINT fk_cuenta_cliente FOREIGN KEY (cliente_id) REFERENCES public.clientes(id);


--
-- Name: movimiento_puntos fk_movimiento_puntos_canje; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.movimiento_puntos
    ADD CONSTRAINT fk_movimiento_puntos_canje FOREIGN KEY (canje_id) REFERENCES public.canjes(id);


--
-- Name: movimiento_puntos fk_movimiento_puntos_cliente; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.movimiento_puntos
    ADD CONSTRAINT fk_movimiento_puntos_cliente FOREIGN KEY (cliente_id) REFERENCES public.clientes(id);


--
-- Name: movimiento_puntos fk_movimiento_puntos_compra; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.movimiento_puntos
    ADD CONSTRAINT fk_movimiento_puntos_compra FOREIGN KEY (compra_id) REFERENCES public.compras(id);


--
-- PostgreSQL database dump complete
--



-- ==================== PAGOS (otra base) ====================
--
-- PostgreSQL database dump
--


-- Dumped from database version 16.16 (Debian 16.16-1.pgdg13+1)
-- Dumped by pg_dump version 16.16 (Debian 16.16-1.pgdg13+1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: cobros; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cobros (
    pago_id character varying(64) NOT NULL,
    tipo text NOT NULL,
    monto_centavos bigint NOT NULL,
    moneda text NOT NULL,
    motivo_codigo text DEFAULT ''::text NOT NULL,
    ocurrido_en timestamp with time zone NOT NULL,
    CONSTRAINT cobros_check CHECK ((((tipo = 'pago_aprobado'::text) AND (monto_centavos > 0) AND (motivo_codigo = ''::text)) OR ((tipo = 'pago_rechazado'::text) AND (monto_centavos = 0) AND (motivo_codigo <> ''::text)))),
    CONSTRAINT cobros_moneda_check CHECK ((moneda = 'USD'::text))
);


--
-- Name: cobros cobros_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cobros
    ADD CONSTRAINT cobros_pkey PRIMARY KEY (pago_id);


--
-- PostgreSQL database dump complete
--



-- ==================== ROLES Y PERMISOS (sin contraseñas) ====================
-- API y cola, en la base API. Configurar contraseñas solo con el mecanismo privado del despliegue.
CREATE ROLE lealcaf_api LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
CREATE ROLE lealcaf_cola LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO lealcaf_api;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM lealcaf_api;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM lealcaf_api;
GRANT SELECT ON sucursals, clientes, recompensas, cuenta TO lealcaf_api;
GRANT INSERT (cedula, nombre, correo, telefono, fecha_registro, activo, origen_registro, fecha_consentimiento_contacto) ON clientes TO lealcaf_api;
GRANT INSERT (usuario, password_hash, rol, cliente_id) ON cuenta TO lealcaf_api;
GRANT SELECT, INSERT ON compras, movimiento_puntos, canjes TO lealcaf_api;
GRANT UPDATE (estado) ON canjes TO lealcaf_api;
GRANT SELECT, INSERT ON solicitudes_pago, eventos_pago TO lealcaf_api;
GRANT UPDATE (estado, monto_pagado_centavos, compra_id, motivo_codigo) ON solicitudes_pago TO lealcaf_api;
GRANT UPDATE (procesado_en) ON eventos_pago TO lealcaf_api;
GRANT UPDATE (id) ON clientes TO lealcaf_api;
GRANT USAGE ON SEQUENCE clientes_id_seq, cuenta_id_seq, compras_id_seq, movimiento_puntos_id_seq, canjes_id_seq TO lealcaf_api;

GRANT USAGE ON SCHEMA public TO lealcaf_cola;
GRANT SELECT, INSERT ON eventos_pago TO lealcaf_cola;
GRANT UPDATE (procesado_en) ON eventos_pago TO lealcaf_cola;
GRANT SELECT, INSERT ON eventos_conversion TO lealcaf_api;
GRANT UPDATE (cliente_id, registro_en, operacion_en, pago_id) ON eventos_conversion TO lealcaf_api;
-- PAGOS: estas sentencias se ejecutan exclusivamente en la base de Pagos.
CREATE ROLE lealcaf_pagos LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
GRANT USAGE ON SCHEMA public TO lealcaf_pagos;
GRANT SELECT, INSERT ON cobros TO lealcaf_pagos;
