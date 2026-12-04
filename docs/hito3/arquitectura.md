# Frontera HTTP del criterio 3.4

El criterio 3.4.3 pide que los paquetes de los manejadores HTTP carezcan de imports directos de GORM, `database/sql` y sqlc (págs. 10 y 19 del enunciado).

`internal/transporte` registra REST, GraphQL, IA, WebSocket y salud, además de sesión, CORS, límites y logs HTTP. Sus manejadores toman los DTO y llaman a los servicios. REST y `internal/herramientas` usan las mismas comprobaciones de negocio para la identidad y el rol. Compras, canjes, transacciones y puntos se resuelven en el servicio y sus repositorios.

`internal/fidelizacion` conserva la validación de identidad, el contador de intentos y el hub de avisos. `main.go` conecta los repositorios al servicio y le entrega al manejador de salud una función que comprueba la base. Los adaptadores HTTP anteriores se compilan como compatibilidad de las pruebas en archivos `*_compat_test.go`.

`TestTransportesActivosNoImportanPersistencia` verifica los imports directos de transporte y herramientas. `TestNegocioDeProduccionNoContieneAdaptadoresHTTP` comprueba que la compilación normal del paquete de negocio carece de imports de HTTP, Gin y WebSocket.

```mermaid
flowchart LR
  Web[Cliente web] --> HTTP[transporte: REST / GraphQL / IA / WS]
  Assistant[Inspector o asistente] --> MCP[herramientas: MCP]
  HTTP --> Servicio[Servicio y permisos con Quien]
  MCP --> Servicio
  Servicio --> Repo[Repositorios existentes GORM/sqlc]
  Repo --> API_DB[(PostgreSQL API)]
  Servicio --> WS[Hub WebSocket existente]
  API_DB --> Cola[eventos_pago]
  Cola --> Pagos[Microservicio recibido]
  Pagos --> Pagos_DB[(PostgreSQL Pagos)]
  HTTP --> Asistente[Modelo: interfaz]
  Asistente --> Gemini[Adaptador Gemini]
  Asistente --> Groq[Adaptador Groq]
```
