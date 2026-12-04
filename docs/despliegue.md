# Despliegue de LealCafé

Estado: preparado; no se ha creado ni actualizado ningún servicio externo. Referencia principal: guía de despliegue del docente (11 páginas), corregida el 30 de noviembre, más guía 1 paso 3.5 y guía 3 paso 2.3. No se inventan direcciones ni credenciales.

## 1. Preparar el código

- PORT ya se leía en el corte recibido. Se conserva; Render lo asigna, no fijarlo manualmente allí.
- DATABASE_URL habilita la conexión URI de producción con TLS. La conexión local DB_HOST/DB_PORT/DB_NAME/DB_USER/DB_PASSWORD se conserva si no hay URI. La migración usa DATABASE_URL_MIGRACION, separada de la cuenta de la API.
- Se preserva `channel_binding=require` de Neon. Se verificó que el pgx recibido v5.10.0 ya reconoce esa opción; la corrección real fue permitir URI/TLS, no quitar protecciones ni actualizar ciegamente pgx.
- ORIGENES_PERMITIDOS recibe orígenes completos separados por comas, sin barra final ni comodines. Se comparte con WebSocket. En publicación, HTTPS en el cliente produce WSS en app.js.
- CABECERA_IP queda vacía en local. Solo en Render, según el proxy de la guía, configurar CF-Connecting-IP. No confiar en la primera X-Forwarded-For ni habilitar ese modo en un servidor local expuesto directamente.
- Go y las imágenes de compilación: 1.27.4, con las correcciones de seguridad autorizadas. Mantener usuario nonroot de distroless.

## 2. Neon: bases y roles

En la cuenta que administrará la pareja, crear el proyecto en la región de la guía y PostgreSQL 16. Mantener la base API y la base Pagos separadas. Copiar las URI directas, sin pooling según el procedimiento docente, a un entorno privado. No pegarlas en este documento ni en una conversación.

Crear roles **por SQL**, no por el menú Roles: lealcaf_api para la API, lealcaf_cola limitado a eventos_pago y lealcaf_pagos para su base. Sin SUPERUSER, CREATEDB, CREATEROLE, REPLICATION ni BYPASSRLS. Guardar contraseñas distintas de forma privada. En Neon, comprobar `pg_has_role('<rol>', 'neon_superuser', 'member') = false` para cada rol de aplicación. No usar el dueño para servir peticiones.

El archivo docs/hito3/esquema.sql es referencia documental de ambas bases y permisos, obtenido de PostgreSQL temporal. **No se ejecuta completo en una sola base**. Usar los mecanismos de migración siguientes con las credenciales del dueño y autorización sobre la base elegida.

API, desde Trabajo_autonomo_Lealcaf_hito2:

```powershell
# Establecer DATABASE_URL_MIGRACION de forma privada antes de este comando.
go run . migrar
```

Antes de esa migración deben existir lealcaf_api y lealcaf_cola. En producción no activar DEMO_DATA; el catálogo y las sucursales deben reflejar datos de negocio revisados. No publicar el saldo artificial de la semilla del taller. Crear cuentas dedicadas de demostración y configurar sus accesos privados; nunca usar cuentas personales como ejemplos.

Después de la migración original, aplicar la ampliación con psql conectado mediante la URI del dueño de la API.

```powershell
psql -v ON_ERROR_STOP=1 -f db/hito3/aplicar.sql
```

Configurar PGHOST/PGPORT/PGDATABASE/PGUSER/PGPASSWORD/PGSSLMODE y channel binding según la conexión privada, o usar un mecanismo privado equivalente. No incluir la URI en capturas. aplicar.sql registra 001_embudo una sola vez y restaura sus permisos específicos si la migración original volvió a limitarlos.

Con la misma conexión privada del dueño, configura `LEALCAFE_ADMIN_USUARIO` y `LEALCAFE_ADMIN_PASSWORD` solo para la preparación. Desde `Trabajo_autonomo_Lealcaf_hito2`, ejecuta el alta del administrador dedicado y del catálogo inicial. Con `DEMO_DATA` desactivado, los primeros clientes empiezan con saldo cero. Las cuentas de clientes de la demostración pueden crearse desde el registro público.

```powershell
go run ./cmd/preparar-publicacion
```

Pagos, desde pagos/:

```powershell
# PAGOS_DATABASE_URL debe apuntar temporalmente al dueño de la base de Pagos.
go run . migrar
```

Conceder SELECT e INSERT en cobros a lealcaf_pagos, más USAGE en public y CONNECT en su base. En ejecución, PAGOS_DATABASE_URL usa lealcaf_pagos, no el dueño. COLA_DATABASE_URL apunta a la base de la API con lealcaf_cola; ese rol no puede consultar clientes, compras, canjes ni solicitudes_pago.

## 3. Render: servicios web

Solicitar acceso a la organización del repositorio siguiendo la guía si Render no lo muestra. Usar la instancia Free indicada por el docente, confirmar las condiciones actuales antes de crear recursos y no introducir una tarjeta si la plataforma la exige; en ese caso seguir la ruta de respaldo de la guía.

| Servicio | Directorio/contexto | Dockerfile | Variables de ejecución |
| --- | --- | --- | --- |
| API y MCP juntos | Raíz del repositorio | Dockerfile | DATABASE_URL con lealcaf_api y TLS; JWT_SECRET nuevo; ORIGENES_PERMITIDOS con el cliente real; CABECERA_IP=CF-Connecting-IP; PROVEEDOR_IA; claves/modelos; LIMITE_IA_POR_HORA=10 |
| Pagos | pagos/ | pagos/Dockerfile | PAGOS_DATABASE_URL con lealcaf_pagos y TLS; COLA_DATABASE_URL con lealcaf_cola y TLS |

Health check de ambos: GET /salud. MCP se publica como `/mcp` de la API, no como un tercer servicio; su salud es la de la API, según la precisión de la guía 3. No poner DATABASE_URL_MIGRACION ni las credenciales del dueño en la ejecución normal.

La cuota de IA es por cuenta y proceso. El plan de demostración usa una instancia; un despliegue con varias réplicas requeriría una cuota compartida, que no se afirma implementada.

## 4. Cliente y contrato estáticos

Crear un Static Site conectado al repositorio. Como el cliente recibido es HTML/JS y no Vite, se adapta el paso de construcción sin introducir otro framework:

- Build Command: `node scripts/preparar-cliente.mjs`.
- Publish Directory: `.hito3-auditoria/cliente-publicable` (solo archivos públicos generados, no la carpeta completa de auditoría).
- URL_API_PUBLICA: origen HTTPS real de la API.
- URL_CLIENTE_PUBLICA: origen HTTPS real del sitio, para og:image absoluta.
- CLOUDFLARE_ANALYTICS_TOKEN: identificador público real de Web Analytics, cuando exista.
- NODE_VERSION: 22, conforme al ejemplo del docente.

El constructor genera HTML, CSS, JavaScript, la imagen y la documentación pública a partir de una lista de archivos. El contrato queda en `/docs/api.html`, OpenAPI en `/docs/openapi.yaml` y el esquema en `/docs/esquema.graphql`. El HTML lleva el mismo documento OpenAPI con el origen HTTPS de la API y sirve su visor Redoc desde el propio sitio.

Configurar después ORIGENES_PERMITIDOS en la API con el origen exacto de ese sitio. Revisar que og:image abra con HTTPS y que registro enlace privacidad. La analítica debe cargarse y registrar una visita de ensayo **antes** de publicar el enlace social. No completar la tabla de conversión con ensayos técnicos.

## 5. Comprobaciones desde fuera

| Petición | Local verificado | En Render |
| --- | --- | --- |
| Ruta protegida sin sesión | 401 | Pendiente |
| Login con cuenta dedicada | 200 | Pendiente |
| Consulta propia | 200 | Pendiente |
| Cambio con rol cliente | 403 | Pendiente |
| Cambio válido con administrador | 200 | Pendiente |
| Transición prohibida | 422 | Pendiente |

Guardar CORS permitido/ajeno y ráfaga de login cambiando X-Forwarded-For como indica la guía. El sexto intento local da 429; en Render debe seguir contando la IP fiable. Comprobar /salud de API/Pagos, WSS con dos clientes, las dos consultas GraphQL, las dos IA reales, el 503 del proveedor fallando y el 429 de la cuota.

Pagos puede dormirse en el plan gratuito según la guía: abrir /salud antes de la demostración y esperar que despierte. No instalar un servicio que lo despierte continuamente. La latencia de arranque de la plataforma no es el tiempo de procesamiento del modelo; ensayar con servicios ya despiertos.

## Despliegue

- API: pendiente de URL real.
- Pagos: pendiente de URL real.
- Cliente y contrato: pendientes de URL real.
- MCP: pendiente de URL de la API + /mcp.
- Bases y región: pendientes de configuración real de Neon.

### D1 · Dónde y por qué

Se prepara la API/MCP y Pagos como servicios Docker de Render, el cliente/contrato como sitio estático y las bases separadas en Neon, siguiendo el docente. No se elige la base gratuita temporal de Render para el producto.

### D2 · Las variables

Secretos: URI con contraseña, JWT_SECRET, contraseñas de roles, claves Gemini/Groq. Configuración pública: PORT, orígenes, cabecera del proxy, proveedor/modelos, cuota y URLs públicas. El identificador de Web Analytics es público y se incorpora al cliente. El secreto JWT de publicación debe ser distinto del de desarrollo.

### D3 · Lo que cambia en internet

El proxy sustituye la dirección de conexión por su dirección local; por eso la guía usa CF-Connecting-IP. No se toma la primera X-Forwarded-For, que puede aportar el cliente. Las semillas de demostración se desactivan en producción. Las condiciones de reposo y de acceso a la organización se verifican con la plataforma real, sin inventar resultados.
