# Frontera HTTP del criterio 3.4

El profesor exige que los paquetes de los manejadores activos no importen GORM, database/sql ni sqlc (enunciado §5.4 y criterio 3.4, páginas 10 y 19). No exige cambiar Gin, GORM ni la tecnología del cliente.

Se añade internal/transporte para los adaptadores HTTP activos de las entidades, usando aliases de los DTO exportados originales y llamadas al mismo Servicio. Los permisos que necesitan ambas puertas se expresan en métodos nuevos con Quien; REST y MCP pasan la identidad al negocio. No se copian reglas de compra, saldo, canje, pago, transacción ni acreditación.

Se conserva intacto el código recibido de manejadores/rutas como compatibilidad del corte previo y para ejecutar sus pruebas sin modificarlas. El arranque de producción utiliza el transporte nuevo. La autenticación y el hub WebSocket recibidos se reutilizan como colaboradores; no se reemplazan.

Cambio adicional y acotado de main.go para cumplir la instrucción de ejecutar lo exigido por el ingeniero:

```diff
- servicio := fidelizacion.ConfigurarRutasConRepositorio(r, repo, auth)
+ servicio := extensiones.ConectarNegocio(r, repo, auth, duracion)
```

El ensamblador nuevo configura los mismos avisos y devuelve el mismo tipo de servicio. Las URLs y cuerpos REST se mantienen. Se verifican las pruebas originales, el transporte nuevo y los recorridos reales locales; se conservan los originales por hash.

Verificación de imports directos: `go list -f '{{join .Imports "\n"}}' ./internal/transporte` y la misma comprobación para ./internal/herramientas. La presencia del paquete heredado con funciones de compatibilidad queda explícita: no se ha eliminado ni se presenta como una migración destructiva de todo el dominio. Las dependencias de persistencia se resuelven en el arranque/repositorios, no en los nuevos manejadores.

```mermaid
flowchart LR
  Web[Cliente existente y componentes nuevos] --> HTTP[transporte: REST / GraphQL / IA]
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
