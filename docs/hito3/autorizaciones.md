# Registro de propuestas y autorizaciones

Raíz exacta: `C:\Users\anchu\Documents\LealCafe_Hito3_Para_Probar\LealCafe_Hito3`.
Estado actualizado al 4 de diciembre de 2026: A y B fueron autorizados expresamente y aplicados. C se aplicó tras la instrucción posterior «RU HAZ LO QUE EL INGENIERO PIDA». Los fragmentos siguientes conservan la propuesta original para revisión histórica; el estado y diff final están en [conservacion.md](conservacion.md).

## A. Integración mínima y configuración de publicación

| Archivo bajo la raíz | Cambio concreto y fragmento revisable | Requisito del docente | Impacto y alternativa |
| --- | --- | --- | --- |
| `Trabajo_autonomo_Lealcaf_hito2/main.go` | [main.go.patch](propuestas/main.go.patch): importar extensiones; llamar `extensiones.Registrar(r, sqlDB, servicio, auth)`; seleccionar las nuevas conexiones de entorno; JSON y ocultación del token MCP antes de registrar peticiones. | 2.4, 2.6, 2.7; guía 2 paso 2.2, guía 3 paso 2.3; despliegue fase 1; 3.4. | Usa el mismo servicio y el mismo hub WS. Mantiene las rutas originales. Sin el cambio, las piezas nuevas solo pueden probarse en httptest y no están accesibles en el producto. |
| `Trabajo_autonomo_Lealcaf_hito2/go.mod` | [go.mod.patch](propuestas/go.mod.patch): SDK MCP oficial `v1.8.0`, `github.com/graphql-go/graphql v0.8.1` e indirectas que necesita el SDK. | Guía MCP paso 2.1; reportes 2.4. | El material recibido de GraphQL es el apartado 4.4/rúbrica; no se recibió una guía separada ni se prescribe una librería. graphql-go es una elección de implementación propuesta, no una exigencia atribuida al docente. No se sustituyen Gin ni GORM. |
| `Trabajo_autonomo_Lealcaf_hito2/go.sum` | Incorporar los hashes correspondientes a go.hito3.sum; no borrar las dependencias originales. | Compilación reproducible de 2.4 y 2.7. | Hasta aprobar, los ensayos usan exclusivamente `-modfile=go.hito3.mod -tags=hito3`. Se quitará la etiqueta temporal de los archivos nuevos al integrar. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/cors.go` | [cors.go.patch](propuestas/cors.go.patch): `AllowedOrigins: origenesFront()`. | 2.5; despliegue paso 1.4. | Permite el origen HTTPS configurado; por defecto mantiene localhost. No introduce comodín. Alternativa: conservar CORS local e impedir el uso del cliente publicado. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/avisos.go` | [avisos.go.patch](propuestas/avisos.go.patch): `OriginPatterns: origenesFront()`. | 2.3, HTTPS/WSS, despliegue. | Conserva la implementación WS, las suscripciones y el aislamiento. Cambia únicamente la lista de orígenes configurada. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/limite.go` | [limite.go.patch](propuestas/limite.go.patch): usar `ipLoginDesdeProxy` cuando se configura CF-Connecting-IP. | 2.5; despliegue paso 1.5. | En local sigue contando RemoteAddr e ignorando X-Forwarded-For. En Render evita que todos compartan los cinco intentos. Configurar la cabecera solo detrás del proxy indicado por la guía. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/db.go` | [db.go.patch](propuestas/db.go.patch): sustituir la concatenación de identificador en Raw por siete consultas literales a las secuencias existentes. | 2.5 prohíbe Raw/Exec/Query/Where con SQL concatenado. | La expresión actual escapa el identificador con PostgreSQL: no se afirma que sea una inyección explotable. El cambio cumple la revisión estática conservando el comportamiento y los nombres de secuencias actuales. Requiere repetir las pruebas de migración. |
| `cliente/index.html` | [index.html.patch](propuestas/index.html.patch): cargar hito3-config.js y hito3.js después de app.js. | Pantallas 2.4/2.6 y analítica 1.4. | Añade componentes con las clases actuales; no cambia CSS, colores ni distribución existente. Sin cargarlo, la interfaz nueva no aparece. |
| `cliente/app.js` | [app.js.patch](propuestas/app.js.patch): iniciar/retirar los componentes con la sesión y conservar el origen inicial al registrar. | Integración del cliente, 1.4, 2.4, 2.6. | Tres inserciones/reemplazos pequeños; no se reimplementan compra, pago ni canje. No se guarda el JWT en almacenamiento persistente. |
| `.gitignore` | [.gitignore.patch](propuestas/.gitignore.patch): excluir `.hito3-auditoria/`. | Conservación del original y protección de secretos, 2.5. | Evita subir respaldo, ejecutables, registros y credenciales efímeras de la auditoría. No excluye código entregable ni pruebas. |

La migración nueva `Trabajo_autonomo_Lealcaf_hito2/db/hito3/001_embudo.sql` está probada únicamente en una base temporal exclusiva. Ejecutarla en la base del proyecto es otra acción: no se ejecutará allí por aprobar solamente estos parches de código.

## B. Seguridad autorizada y aplicada

La propuesta B fue aprobada. Se actualizaron compilador, módulos y dos Dockerfiles; las pruebas y el análisis final de los tres módulos pasan sin vulnerabilidades alcanzables. Backend conserva tres avisos no alcanzables en módulos requeridos. [Versiones y resultados](pruebas-y-seguridad.md). Falta CI real de GitHub.

## C. Documentación y privacidad existentes

Se aplicaron las tres propuestas tras documentar su relación con la rúbrica y recibir la instrucción posterior del usuario. Los documentos conservan el contenido anterior y los seis títulos de privacidad; no se inventaron URLs, métricas ni pruebas humanas.

## D. Separación de paquetes del criterio 3.4

Tras explicar la necesidad y bajo la instrucción posterior del usuario se añadió una frontera HTTP activa en internal/transporte y se cambió su composición en main.go. AST y regresión verifican que los transportes activos no importan persistencia. Los manejadores heredados quedan en fidelizacion para compatibilidad; ese paquete todavía importa GORM/sqlc. Se deja visible esta salvedad ante una revisión literal que incluya código heredado. [Arquitectura](arquitectura.md).

También se corrigió resultado_pago_gorm.go conforme a guía 1, paso 1.6: descartar mensajes inválidos sin bloquear los válidos; errores reales de registros conocidos conservan reintento. Se probó con PostgreSQL sin cambiar pruebas originales. No se atribuye esta corrección a una aprobación individual previa del grupo A/B.
