# Conservación del trabajo recibido

Cierre documental: 4 de diciembre de 2026, Ecuador. Se verificó el SHA-256 de los 89 archivos originales contra el ZIP tomado antes de editar. Resultado: **69 intactos, 20 modificados y cero eliminados**. Ninguna prueba original cambió. Se conservan estilos, recursos, ejecutable, migraciones y README originales.

No había carpeta .git al recibir el proyecto; esta verificación no se presenta como historial Git. El respaldo y los hashes están en `.hito3-auditoria/original-intacto.zip`, `original-manifest.json` y `conservacion-final.json`. El diff completo contra el respaldo está en `.hito3-auditoria/cambios-originales.patch`; son artefactos privados excluidos del repositorio. La lista de archivos nuevos está en `.hito3-auditoria/archivos-nuevos.txt`.

## Autorización y propósito

- A, autorizado expresamente: diez archivos para conectar extensiones, dependencias, sesión del cliente, orígenes, IP del proxy, SQL literal y exclusión de artefactos privados.
- B, autorizado expresamente: parches de seguridad de los tres módulos y dos Dockerfiles. La serialización del aviso rechazado se resolvió mediante un archivo nuevo y pruebas adicionales.
- C: después de documentar la relación con la rúbrica, el usuario indicó «RU HAZ LO QUE EL INGENIERO PIDA». Se completaron hoja, ocho decisiones y privacidad; URLs, mediciones y personas siguen explícitamente pendientes.
- Bajo esa última instrucción general, después de explicar la necesidad, se conectó la frontera HTTP nueva desde main.go (3.4) y se corrigió el consumo de resultados inválidos en resultado_pago_gorm.go (guía 1, paso 1.6). No se atribuye a estos dos ajustes una aprobación individual de A/B que no tuvieron.

La nueva frontera activa vive en internal/transporte y no importa persistencia. Los archivos heredados de manejadores se conservan para compatibilidad y pruebas originales; no se movieron ni borraron. [Arquitectura](arquitectura.md).

## Originales modificados

| Archivo | Justificación |
| --- | --- |
| `.gitignore` | A: integración mínima autorizada. |
| `Dockerfile` | B: compilador o dependencia corregida. |
| `go.mod` | B: compilador o dependencia corregida. |
| `go.sum` | B: compilador o dependencia corregida. |
| `cliente/app.js` | A: integración mínima autorizada. |
| `cliente/index.html` | A: integración mínima autorizada. |
| `cliente/privacidad.html` | C: documento o aviso exigido por el docente. |
| `docs/decisiones.md` | C: documento o aviso exigido por el docente. |
| `docs/hito3_hoja.md` | C: documento o aviso exigido por el docente. |
| `pagos/Dockerfile` | B: compilador o dependencia corregida. |
| `pagos/go.mod` | B: compilador o dependencia corregida. |
| `pagos/go.sum` | B: compilador o dependencia corregida. |
| `Trabajo_autonomo_Lealcaf_hito2/go.mod` | A/B: integración y dependencias mínimas autorizadas. |
| `Trabajo_autonomo_Lealcaf_hito2/go.sum` | A/B: integración y dependencias mínimas autorizadas. |
| `Trabajo_autonomo_Lealcaf_hito2/main.go` | A y conexión posterior de frontera HTTP: composición de la API, sin reemplazar el negocio. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/avisos.go` | A: integración mínima autorizada. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/cors.go` | A: integración mínima autorizada. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/db.go` | A: integración mínima autorizada. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/limite.go` | A: integración mínima autorizada. |
| `Trabajo_autonomo_Lealcaf_hito2/internal/fidelizacion/resultado_pago_gorm.go` | Guía 1, paso 1.6: descartar mensajes inválidos sin bloquear los posteriores; errores de datos conocidos siguen reintentándose. |

## Límites

No se modificaron bases del proyecto ni se desplegó, hizo push, merge o publicación social. Los ensayos usaron bases, volúmenes, roles y cuentas ficticias separados. No se inventaron evidencias humanas, commits, métricas públicas ni predicciones del cambio futuro.
