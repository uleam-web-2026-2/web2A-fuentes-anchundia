# Pruebas y seguridad verificadas

Resultados locales del código integrado, revisados el 4 de diciembre de 2026. Los registros completos se conservan en `.hito3-auditoria/`, excluida de Git por contener conexión y sesiones efímeras. Las cuentas son ficticias; estas verificaciones no sustituyen P1–P5.

| Verificación | Resultado real | Evidencia local |
| --- | --- | --- |
| Backend, Go test con PostgreSQL habilitado | 111 pruebas de nivel superior PASS; cero fallos y cero omitidas | pruebas-backend-final.jsonl |
| Pagos, Go test con PostgreSQL habilitado | 4 pruebas de nivel superior PASS; cero fallos y cero omitidas | pruebas-pagos-final.jsonl |
| Módulo raíz | Compila; no contiene casos de prueba | pruebas-raiz-final.jsonl |
| go vet en los tres módulos | Sin diagnósticos | vet-backend.txt, vet-pagos.txt, vet-raiz.txt |
| govulncheck en los tres módulos | Cero vulnerabilidades alcanzables; backend conserva tres avisos en módulos requeridos cuyo código vulnerable no se llama | vulnerabilidades-*-final.txt |
| Gitleaks | Cero hallazgos con configuración documentada; no equivale a escanear un commit publicado | gitleaks-final.json |
| Redocly | Contrato canónico sin errores ni avisos; HTML generado | redocly-hito3.txt, redocly-html.txt |
| Docker/Compose | Ambas imágenes construidas; migraciones y arranque completos; runner nuevo idempotente | compose-cierre.txt y registros de migración |
| Cliente Chromium sobre Compose real | Compra, cupón, perfil/sucursal, asistente, reportes, salida de sesión y móvil; sin errores JS | cliente-local.json, capturas/ |
| MCP Inspector oficial | Lista las cinco herramientas mediante Streamable HTTP y JWT | inspector-local.txt |
| Escritura MCP y WS | Mismo servicio; aviso al dueño en menos de cinco segundos | mcp-ws-local.json |

## Recorridos de integración

Con Pagos apagado, la API sigue respondiendo 200 y la solicitud queda pendiente. Al iniciarlo, el ensayo recupera el resultado en **1,157 segundos** sin reenviar. Repetir el pago por HTTP y repetir mensajes produce un cobro, una compra y cuatro puntos. El rechazo no suma puntos e incluye tipo e id; otro cliente no recibe el aviso. Evidencia: recorrido-local.json.

GraphQL ejecutó ambas consultas contra PostgreSQL real, comprobó 401/403 y rechazó consultas que exceden límites. Los adaptadores IA se verificaron contra servidores HTTP falsos con los formatos de Gemini y Groq: Gemini está incluido en el recorrido integrado; Groq devolvió 200 en 0,031 s. La falla simulada devolvió 503 útil en 0,016 s. Hay pruebas adicionales de cancelación y máximo de 4 s, cuota 10/h por cuenta y 429 al superarla. **No se hizo una llamada con claves reales de los proveedores.** Un intento de recorrido completo Groq sufrió un reset del cliente Python al consultar MCP sin token; no se declara como recorrido completo aprobado. Las pruebas específicas de Groq y las de autenticación MCP sí pasaron por separado.

Pruebas significativas: TestPostgresReintentoDevuelveElMismoCobro (original), TestResultadoInvalidoNoBloqueaUnPagoValido, TestSolicitudConDatosInconsistentesNoSeDescartaComoDesconocida, TestFronteraHTTPMantieneSeisPeticionesHito2, TestRutasIntegradasExigenSesionYRol y TestTransportesActivosNoImportanPersistencia. Las pruebas originales están intactas.

## Seguridad y alcance

Go 1.27.4 en los tres módulos y dos Dockerfiles. Backend: quic-go 0.59.1, x/net 0.60.0 y x/text 0.42.0 (mínimo requerido por x/net); transitivas crypto 0.57.0, sync 0.23.0 y sys 0.48.0. Raíz/Pagos: x/text 0.41.0 y sync 0.22.0. Se aplicaron parches dirigidos, no una actualización indiscriminada.

Gitleaks conserva excepciones limitadas para checksums públicos de go.sum y el literal de secreto ficticio de una prueba original; no se ocultaron credenciales reales. La carpeta privada de auditoría está excluida y no debe publicarse. Los logs del producto ocultan tokens de WS/MCP y emplean JSON. El SQL nuevo es parametrizado; los roles y permisos están documentados en esquema.sql.

## Reproducción y pendientes

Los comandos y variables de las bases exclusivas están en [README_HITO3](../../README_HITO3.md). Ejecutar go test, go vet y govulncheck dentro de cada módulo: la raíz no incluye automáticamente los otros dos. Las pruebas PostgreSQL se omiten sin sus variables y no deben declararse verificadas en ese caso.

El workflow está preparado, pero falta una ejecución real de GitHub Actions sobre el repositorio de la organización. También faltan HTTPS/WSS públicos, Claude en lenguaje natural, claves IA reales y analítica activa. Las capturas técnicas no son consentimientos, SUS, personas del público ni conversiones reales.
