# Atención presencial: registro, puntos y recompensas

## Uso desde administración

1. En **Clientes**, elige **Número de cliente** o **Teléfono** en el desplegable **Buscar por**, escribe el dato y pulsa **Buscar**. Si el teléfono es compartido, elige el nombre y número correctos. Para una ficha nueva, abre **Registrar cliente presencial** e ingresa el nombre y el teléfono.
2. Entrega y conserva su **número de cliente**. El registro deja ese número listo en el formulario de **Mostrador** y consulta su perfil. Empieza con cero puntos y no crea una cuenta para iniciar sesión.
3. En **Mostrador**, elige la sucursal e ingresa el total de la venta. Cada dólar completo acredita un punto, con la vigencia existente de seis meses. El mensaje confirma los puntos acreditados.
4. En **Clientes**, consulta su número y abre **Canjear en mostrador**. Elige recompensa y sucursal. Revisa el costo y el saldo que quedaría, y confirma cuando se entregue la recompensa. El administrador puede hacerlo también para un cliente que sí tenga cuenta web.
5. Si se pierde la respuesta, pulsa **Reintentar el mismo registro/canje**. Durante esa sesión se conserva el identificador original para recuperar la misma operación. No abras otra operación para resolver una respuesta incierta. Al cerrar la pestaña se pierde ese intento en memoria: consulta el perfil y los canjes administrativos antes de repetir una entrega.

El filtro de **Mis canjes** conserva Todos, Solicitados, Confirmados y Cancelados. Se mantiene al actualizar o recibir avisos; al solicitar una recompensa vuelve a Todos para mostrar el canje nuevo y oculta el detalle de un canje que deja de coincidir con el filtro. Solo muestra los últimos 50 canjes que devuelve el historial existente.

## Contrato y decisiones

| Ruta | Permiso | Resultado |
| --- | --- | --- |
| `POST /clientes/presenciales` | Administrador | `201` con `cliente_id`; el mismo UUID y datos recuperan el mismo número. |
| `POST /clientes/presenciales/busqueda` | Administrador | Hasta diez coincidencias exactas por teléfono, solo nombre y número de ficha presencial. |
| `POST /compras` | Administrador | Venta y acumulación con las reglas ya existentes. |
| `POST /clientes/{id}/canjes/mostrador` | Administrador | `201` al confirmar; `200` al recuperar un intento idéntico. |

El [contrato OpenAPI](../openapi.yaml) contiene ejemplos JSON y errores. Las rutas de registro, búsqueda y canje limitan el cuerpo a 4096 bytes. El rol se comprueba tanto en HTTP como en el servicio. Una referencia reutilizada con otros datos devuelve `400`. Los datos de cliente, sucursal, recompensa y costo se validan en el servidor; saldo insuficiente o cliente/sucursal inactivos devuelven `422`.

El registro conserva la separación entre cliente del negocio y cuenta de acceso. El teléfono se usa para recuperar la ficha y no concede autorización de publicidad. Las fichas anteriores sin teléfono siguen disponibles por número. La búsqueda compara el número completo, admite el prefijo +593 y envía el dato en el cuerpo de la solicitud.

El canje bloquea la fila del cliente en PostgreSQL, igual que las ventas y confirmaciones anteriores. Dentro de una transacción comprueba el saldo, crea un canje confirmado, guarda la referencia única `(cliente_id, solicitud_id)` y registra un solo movimiento negativo. Una falla revierte las tres escrituras. Un reintento consulta el canje guardado antes de validar de nuevo el catálogo o saldo. Los avisos al cliente y a administración se publican después del commit y no se repiten al recuperar el intento.

Se mantiene la frontera HTTP → servicio → repositorio. El puerto de mostrador usa el adaptador GORM; `RepositorioSqlc` lo hereda para esta operación nueva, conservando sus consultas anteriores mediante sqlc. Ambos comparten el bloqueo de la fila del cliente para evitar un doble gasto entre la web y el mostrador.

## Migración y publicación

Se trabaja en `hito3`, se integra en `main` y se mantiene separado `cambio-del-cliente`. El push a Git no demuestra por sí solo que Render haya publicado esta versión.

Antes de publicar la API y el cliente nuevos, aplica **solo en la base API y con el propietario** la migración adicional. Usa las variables PostgreSQL privadas, sin escribir credenciales en comandos compartidos:

```powershell
psql -v ON_ERROR_STOP=1 -f Trabajo_autonomo_Lealcaf_hito2/db/hito3/002_mostrador.sql
```

Añade `canjes_mostrador`, su clave compuesta, referencia al canje y permisos `SELECT, INSERT` para `lealcaf_api`; registra la versión una sola vez. Puede repetirse y no modifica canjes, puntos, compras ni cuentas anteriores. No usa la base de Pagos. El esquema y el índice también forman parte de la migración GORM habitual. `db/hito3/aplicar.sql` incorpora la ampliación y restaura sus permisos; Compose la aplica mediante su preparación habitual.

En Neon, proyecto `lealcafe`, rama `production`, la API publicada ya esperaba esta tabla y faltaba aplicar `002_mostrador`. Se aplicó la migración y se verificaron el registro de la versión y los permisos `SELECT` e `INSERT` para `lealcaf_api`. Para comprobar el canje reportado se debe recuperar el mismo intento en la sesión que conserva la referencia.

Publica después la API y el sitio estático desde `main`. El sitio usa `node scripts/preparar-cliente.mjs`. Verifica en Render la revisión **Live** de ambos y ensaya el flujo con datos ficticios separados de las estadísticas. La publicación y la migración en producción requieren acceso a Render/base y no se declaran verificadas solo con pruebas locales o CI.

## Verificación reproducible

```powershell
go -C Trabajo_autonomo_Lealcaf_hito2 test -mod=readonly ./...
go -C Trabajo_autonomo_Lealcaf_hito2 vet -mod=readonly ./...
```

Las pruebas nuevas cubren registro sin cuenta, permisos, validaciones, venta/acumulación, confirmación, reintentos, rechazo por saldo, reversión completa y aviso después del commit. Las pruebas PostgreSQL, con `LEALCAF_TEST_POSTGRES_DSN` dirigido exclusivamente a una base desechable, usan esquemas temporales y cubren GORM/sqlc: dos reintentos simultáneos, dos entregas distintas y una confirmación web compitiendo con mostrador. También comprueban la migración repetida y sus permisos cuando existe el rol de pruebas. Sin esa variable se omiten explícitamente; GitHub Actions la configura.

Las pantallas se prueban con una API simulada y tráfico externo bloqueado. No crean usuarios ni visitas en producción. Requieren Node 22 o posterior y Playwright 1.62.1 con Chromium, instalado fuera de las dependencias del producto:

```powershell
npm install --prefix .hito3-auditoria/web-qa --no-package-lock --ignore-scripts playwright@1.62.1
node .hito3-auditoria/web-qa/node_modules/playwright/cli.js install chromium
$env:LEALCAFE_PLAYWRIGHT = (Resolve-Path .hito3-auditoria/web-qa/node_modules/playwright).Path
node scripts/verificar-mostrador-web.cjs
node scripts/verificar-mis-canjes-web.cjs
```

Son 9 comprobaciones de mostrador y 13 de Mis canjes. El ensayo de mostrador incluye el teléfono obligatorio y la selección entre fichas con un mismo número. Se puede indicar un navegador Chromium instalado con `LEALCAFE_CHROMIUM`. GitHub Actions ejecuta ambas suites con la API simulada.

## Para la defensa

El cliente presencial tiene una ficha del negocio, aunque no tenga cuenta web. Las ventas generan puntos y el administrador puede entregar una recompensa directamente. El UUID identifica una operación, el bloqueo protege el saldo ante concurrencia y la transacción impide guardar un canje sin su descuento. Son tres controles distintos: un reintento no equivale a una nueva entrega.

Implementación y comprobaciones asistidas por Codex; no se añadieron resultados humanos ni estadísticas de campaña.
