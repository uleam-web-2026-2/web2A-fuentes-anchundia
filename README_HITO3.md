# LealCafé · ampliación del Hito 3

Este documento complementa el README recibido y conserva el avance del compañero. La [auditoría](docs/hito3/auditoria.md) compara las 73 comprobaciones de los 15 criterios de la rúbrica. [Trazabilidad de cambios](docs/hito3/trazabilidad-parches.md) distingue requisitos del docente y decisiones de implementación.

## Qué añade esta entrega de código

- [Atención presencial](docs/hito3/atencion-presencial.md): registro sin cuenta web, puntos por ventas y canje administrativo con reintentos sin doble descuento.
- Dos reportes administrativos GraphQL con datos de PostgreSQL, sesión/rol y límites de profundidad/complejidad.
- Asistente de recompensas con interfaz Modelo, adaptadores Gemini y Groq, validación contra el catálogo, timeout y cuota por cuenta.
- MCP oficial v1.8.0 en /mcp de la misma API: cinco herramientas y dos operaciones de escritura con permisos del negocio.
- Componentes que reutilizan el diseño y la sesión existentes; consultas de perfil/sucursal que estaban pendientes.
- Embudo con origen persistido, asociación por JWT y primera conversión desde un pago aprobado con cupón.
- Contrato canónico y HTML nuevos en docs/, pruebas adicionales, workflow CI y plantillas de evidencia real.

El código y las pruebas recibidos se conservan. Los cambios a originales están documentados en [conservacion.md](docs/hito3/conservacion.md). No se inventan resultados humanos ni se declara publicado lo que solo se ha probado localmente.

## Arranque completo local

En Windows, abre `Iniciar Hito 3.exe` desde la raíz con Docker Desktop en modo Linux. El lanzador prepara el entorno privado si hace falta y usa los tres archivos de Compose, incluida la migración del embudo. La [guía de arranque](docs/hito3/pagos.md) incluye la compilación del lanzador para una copia recién descargada.

Docker Desktop levanta PostgreSQL 16 con las variables del archivo local. Para recompilar el lanzador se usa Go 1.27.4.

1. Prepara `.env.hito3` a partir de `.env.example`; conserva un archivo existente sin sobrescribirlo. Completa contraseñas distintas y el secreto JWT privado. Las variables adicionales están en `hito3.env.example`: copia solo las que necesites a tu archivo privado. Nunca subir claves reales.
2. La configuración del Hito 3 aplica `Trabajo_autonomo_Lealcaf_hito2/db/hito3/001_embudo.sql` a la base de ese proyecto. Utiliza el mismo archivo privado si ya existen volúmenes de la demostración. Las verificaciones se hicieron en bases temporales separadas.
3. Valida y levanta los tres archivos de configuración:

```powershell
docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml config --quiet
docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml up -d --build
```

Cliente: [localhost:5173](http://localhost:5173/?ref=prueba). API: [salud](http://localhost:8080/salud). Pagos: [salud](http://localhost:8081/salud). Contrato: [documentación local](http://localhost:5173/docs/api.html). MCP: `http://localhost:8080/mcp`; su salud es la de la API.

Sin claves de IA, el asistente responde 503 con un mensaje útil; compras y canjes funcionan. Sin identificador de Cloudflare, no se carga la analítica externa. Eso no equivale a tener cumplidas las verificaciones públicas de IA/analítica.

Para detener conservando los datos:

```powershell
docker compose --env-file .env.hito3 -f compose.yaml -f compose.hito3.yaml -f compose.extensiones.yaml stop
```

## Pruebas

```powershell
go test -mod=readonly ./...
go -C Trabajo_autonomo_Lealcaf_hito2 test -mod=readonly ./...
go -C pagos test -mod=readonly ./...
```

`go test ./...` desde la raíz no entra a los otros dos módulos. Las pruebas persistentes requieren bases de ensayo:

- `LEALCAF_TEST_POSTGRES_DSN`: DSN clave=valor de PostgreSQL para pruebas originales de la API.
- `PAGOS_TEST_DATABASE_URL`: URI PostgreSQL para la idempotencia de Pagos.
- `HITO3_TEST_DATABASE_URL`: URI de una base **vacía y exclusiva** llamada `hito3_extensiones` para probar la migración y reportes nuevos; requiere el rol lealcaf_api creado en ese servidor. La prueba limpia solo las tablas que creó allí.

Sin esas variables, las pruebas correspondientes se marcan omitidas; no se consideran verificadas. Los resultados reales, herramientas y límites están en [pruebas-y-seguridad.md](docs/hito3/pruebas-y-seguridad.md).

El [ensayo local MCP/WebSocket](docs/hito3/ensayo-mcp-local.md) comprueba permisos, descuento único y avisos con cuentas ficticias, sin depender de claves IA o servicios externos. Crea un canje local y requiere confirmar que se está usando una base de ensayo.

Para govulncheck, ejecutarlo dentro de **cada** módulo. Para secretos, `gitleaks dir . --redact --config .gitleaks.toml`. El workflow con PostgreSQL de servicio pasó para el commit desplegado `64fae86` en `hito3`. [Verificación del Hito 3](https://github.com/uleam-web-2026-2/web2A-fuentes-anchundia/actions/runs/47469945074)

## Publicación y evidencias

La entrega principal se trabaja en `hito3` y se integra en `main`, la rama de publicación indicada por el equipo en Render. Están disponibles el [cliente](https://lealcafe-web.onrender.com), la [API](https://lealcafe-api.onrender.com/salud), [Pagos](https://lealcafe-pagos.onrender.com/salud), [MCP](https://lealcafe-api.onrender.com/mcp) y el [contrato](https://lealcafe-web.onrender.com/docs/api.html). La compra ficticia con origen `ref=prueba` se confirmó por USD 4,50 y acreditó cuatro puntos una sola vez. Las verificaciones y la configuración de Neon están en [docs/despliegue.md](docs/despliegue.md).

El administrador dedicado tiene acceso privado. Se verificaron las métricas en Cloudflare, Neon y Meta y se documentaron cinco pruebas de usabilidad con consentimiento confirmado por el equipo. También se verificaron los dos proveedores de IA en Render y el canje por MCP con aviso WebSocket en un ensayo aislado. El [informe de cierre](docs/hito3/informe_final.md) detalla los resultados y la evidencia pendiente. El [PR del cambio del cliente](https://github.com/uleam-web-2026-2/web2A-fuentes-anchundia/pull/1) permanece abierto para su evaluación.

El guion debe subirse **antes** de la primera prueba humana. Usa exclusivamente P1–P5 en evidencia y los formatos de docs/hito3/pruebas/. La publicación social requiere la analítica instalada y comprobada de antemano. No crear prediccion.md antes de recibir el cambio real del profesor.

Defensa: [mapa de archivos y preguntas](docs/hito3/defensa.md).
