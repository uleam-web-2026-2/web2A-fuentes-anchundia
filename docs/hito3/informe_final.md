# Informe de avance integrado · Hito 3 LealCafé

Revisión actualizada el 6 de diciembre de 2026. **LealCafé está publicado, la campaña de Facebook está activa y se recibieron cinco respuestas SUS.** Se probaron en local tres mejoras de usabilidad y se recopilaron los datos de Facebook, Cloudflare y la base de LealCafé.

Se detuvieron los servicios Docker del ensayo y se conservaron sus volúmenes. Para iniciar el proyecto se siguen los pasos del README_HITO3.

## Materiales y contraste

Se analizaron los cinco PDF del docente (72 páginas), los tres ZIP de código por pasos y la misión del usuario. Se contrastaron los 15 criterios, desglosados en [73 comprobaciones](auditoria.md). [Trazabilidad](trazabilidad-parches.md) distingue la exigencia del docente de elecciones de implementación de Codex. No se atribuyen al profesor nombres de carpetas, archivos .patch o bibliotecas que no prescribe.

## Resultado implementado

- Se preservó el negocio de compras, puntos, canjes y el microservicio de Pagos, junto con todas sus pruebas originales. Se añadieron comprobaciones de regresión e integración.
- Dos reportes GraphQL administrativos, datos PostgreSQL, JWT/rol y límites AST de profundidad/complejidad; esquema, consultas de la hoja y pantallas correspondientes.
- Asistente de recompensas con interfaz Modelo, Gemini/Groq por entorno, salida validada contra catálogo, cálculo del servidor, timeout máximo de 4 s y cuota predeterminada de 10/h por cuenta.
- Cinco herramientas MCP oficiales, incluidas dos escrituras, en /mcp de la misma API y el mismo servicio/hub WS. Permisos de negocio compartidos; sin persistencia directa en herramientas.
- Frontera HTTP activa en paquete nuevo sin importar ORM/SQL. Se conservan los archivos antiguos; no se hizo una sustitución del proyecto del compañero.
- Embudo de origen, llegada, registro y primera conversión válida con cupón; migración adicional y permisos mínimos. Cloudflare Web Analytics mide las visitas del sitio publicado.
- Frontend con las clases y diseño existentes, perfil/sucursal, asistente y reportes; contrato canónico/HTML, documentación de despliegue, hoja, ocho decisiones, privacidad y workflow CI.
- Correcciones acotadas de aviso rechazado, consumo de mensajes inválidos y versiones de seguridad, con pruebas que conservan compatibilidad.

## Conservación y validación

El [registro de conservación](conservacion.md) lista los originales modificados y su autorización. El respaldo previo se verificó por SHA-256; no se eliminó ningún original ni se tocó una prueba recibida. No había .git y no se inventó historial.

Las [pruebas y seguridad](pruebas-y-seguridad.md) contienen cifras, herramientas, resultados y limitaciones. Hay PostgreSQL, API/Pagos y cliente reales en el entorno aislado; los proveedores IA del ensayo son simulados. Las vulnerabilidades alcanzables finales son cero; el análisis de backend conserva avisos no alcanzables en módulos requeridos. Ninguna prueba local se presenta como CI de GitHub o evidencia pública.

En la revisión de cierre pasaron la suite de Go, la validación de OpenAPI, Gitleaks y las nueve comprobaciones de mostrador en navegador. La búsqueda también se probó con PostgreSQL local: alta con teléfono obligatorio, coincidencia con `+593` y acceso restringido a administradores. El ensayo MCP/WebSocket repitió sus nueve comprobaciones y midió 29 ms hasta el aviso al cliente, con un solo descuento incluso al repetir la confirmación.

## Despliegue y analítica

La API, Pagos, MCP y el cliente web están publicados. Las comprobaciones de la compra con cupón, WebSocket, GraphQL y acceso figuran en el [registro de despliegue](../despliegue.md#5-comprobaciones-desde-fuera).

El [corte actualizado hasta el 6 de diciembre a las 17:40 de Ecuador](red_social/evidencias.md#corte-actualizado-del-6-de-diciembre-a-las-1740-de-ecuador) registró **21 visitas al sitio, 7 con referente Facebook** en Cloudflare y **6 llegadas atribuidas, 1 registro y 0 compras con cupón** en Neon para el mismo intervalo. Meta mostró **4 clics en enlaces** para la publicación con el filtro del 5 al 6 de diciembre de su panel. Se conservan los archivos recibidos y los cortes anteriores.

Se aplicó en Neon la migración `002_mostrador` para habilitar el canje en mostrador y se verificaron los permisos `SELECT` e `INSERT` de la API. El diagnóstico y la verificación constan en la [guía de atención presencial](atencion-presencial.md).

## Lo que falta para entregar al ingeniero

1. La entrega publicada de referencia está en `3f5d63c` en `hito3` y `main`. Comprobar GitHub Actions y Render si se publica esta revisión. Mantener separado el PR del cambio.
2. Confirmar las pantallas publicadas de ambos roles y preparar las cuentas de demostración para el verificador.
3. Ambos proveedores devolvieron recomendaciones en Render en el ensayo registrado. Completar la evidencia en vivo de la cuota y del fallo del proveedor. Demostrar una acción MCP desde un asistente en lenguaje natural con aviso visible.
4. Las [cinco respuestas SUS](pruebas/sus.md) promedian 64/100. El equipo confirmó el consentimiento de las cinco personas, todas ajenas al curso. Los tiempos de las tareas figuran como «Sin dato» en los [resultados](pruebas/resultados.md). Las tres mejoras, su commit y sus capturas se detallan en el [registro de problemas](pruebas/problemas.md).
5. En la [medición de la campaña de Facebook](red_social/evidencias.md#consulta-en-vivo-de-los-paneles) queda confirmar la zona horaria de la publicación y preparar el corte hasta la hora oficial de cierre.
6. El [PR #1](https://github.com/uleam-web-2026-2/web2A-fuentes-anchundia/pull/1) desde `cambio-del-cliente` conserva la predicción previa. El recuento sobre el PR completo coincidió en 11 de 17 archivos (64,7 %). Véase el [cálculo de la hoja](../hito3_hoja.md#9-el-cambio-anunciado).

## Para correr y defender

Usar [README_HITO3](../../README_HITO3.md), que complementa el README y el ejecutable originales. La ampliación utiliza los tres Compose; el lanzador recibido corresponde al corte previo. Sin claves reales el asistente devuelve un error controlado y el resto del negocio sigue disponible.

Defensa breve: «Mantuvimos el servicio del compañero y agregamos transportes que reutilizan sus permisos. Pagos sigue separado y comunica por cola, con idempotencia. GraphQL solo consulta; la IA recomienda sobre catálogo validado sin mover puntos; MCP usa el mismo negocio y notifica por el mismo WebSocket. El embudo cuenta únicamente una conversión aprobada con cupón. Probamos fallos, roles y duplicados con datos ficticios, y separamos esos resultados de la evidencia humana y pública pendiente».

Preguntas para ensayar: ¿por qué un reintento no cobra dos veces?, ¿qué pasa si Pagos o la IA falla?, ¿dónde se controla el rol?, ¿cómo se evita una recompensa inventada?, ¿cómo recibe WS un cambio hecho por MCP?, ¿qué tres fechas mide el embudo? El [mapa de defensa](defensa.md) señala archivos y conceptos.
