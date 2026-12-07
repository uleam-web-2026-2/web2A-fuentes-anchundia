# Informe de avance integrado · Hito 3 LealCafé

Revisión actualizada el 6 de diciembre de 2026. **LealCafé está publicado, la campaña de Facebook está activa y se recibieron cinco respuestas SUS.** Se probaron en local tres mejoras de usabilidad y se recopilaron los datos de Facebook, Cloudflare y la base de LealCafé.

Al cerrar la sesión se detuvieron los servicios temporales de auditoría, conservando volúmenes y respaldo. No queda el entorno de ensayo ocupando los puertos del proyecto. Registros: `.hito3-auditoria/detencion-ensayo.txt` y `detencion-postgres.txt`. Para iniciar el proyecto se siguen los pasos del README_HITO3.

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

## Despliegue y analítica

La API, Pagos, MCP y el cliente web están publicados. Las comprobaciones de la compra con cupón, WebSocket, GraphQL y acceso figuran en el [registro de despliegue](../despliegue.md#5-comprobaciones-desde-fuera).

El [corte anterior del dominio LealCafé](red_social/cloudflare-reporte-corte.pdf) muestra **12 visitas**, de las cuales **4 tenían a Facebook como referente**. La [actualización aportada el 6 de diciembre](red_social/evidencias.md#actualización-recibida-el-6-de-diciembre-de-2026) contiene **39 visualizaciones, 6 espectadores y 3 clics generales** de Facebook, y **25 visitas y 25 vistas de página** de Cloudflare en «todos los sitios». Los clics en el enlace y el referente Facebook no aparecen desglosados en las evidencias nuevas. No se realizó una consulta nueva de la base propia; se conserva el corte anterior por separado.

## Lo que falta para entregar al ingeniero

1. Reunir la entrega en `hito3` e integrarla en `main`, la rama de Render indicada por el equipo. Comprobar GitHub Actions y la publicación de la revisión final. Mantener separado el PR del cambio.
2. Confirmar las pantallas publicadas de ambos roles y preparar las cuentas de demostración para el verificador.
3. Configurar las claves de Gemini y Groq en Render y probar ambos proveedores, el manejo de fallos y la cuota. Demostrar una acción MCP desde un asistente en lenguaje natural con aviso visible.
4. Las [cinco respuestas SUS](pruebas/sus.md) promedian 64/100. Los [resultados](pruebas/resultados.md) documentan que las cinco personas eran ajenas al curso. El equipo no dispone de los tiempos ni de un registro del consentimiento de esas sesiones. Las tres mejoras, su commit y sus capturas se detallan en el [registro de problemas](pruebas/problemas.md).
5. En la [medición de la campaña de Facebook](red_social/evidencias.md) quedan por confirmar la hora exacta de la publicación, los clics en el enlace actualizados, el filtro de LealCafé y sus referentes en Cloudflare y una consulta nueva de la base, todos con el mismo intervalo hasta el cierre.
6. El pedido del cambio ya tiene predicción, implementación y [PR #1 abierto](https://github.com/uleam-web-2026-2/web2A-fuentes-anchundia/pull/1) desde `cambio-del-cliente`. Mantenerlo abierto, revisar la regla de pruebas preexistentes y ensayar los criterios en vivo antes del cierre del 7 a las 23:59.

## Para correr y defender

Usar [README_HITO3](../../README_HITO3.md), que complementa el README y el ejecutable originales. La ampliación utiliza los tres Compose; el lanzador recibido corresponde al corte previo. Sin claves reales el asistente devuelve un error controlado y el resto del negocio sigue disponible.

Defensa breve: «Mantuvimos el servicio del compañero y agregamos transportes que reutilizan sus permisos. Pagos sigue separado y comunica por cola, con idempotencia. GraphQL solo consulta; la IA recomienda sobre catálogo validado sin mover puntos; MCP usa el mismo negocio y notifica por el mismo WebSocket. El embudo cuenta únicamente una conversión aprobada con cupón. Probamos fallos, roles y duplicados con datos ficticios, y separamos esos resultados de la evidencia humana y pública pendiente».

Preguntas para ensayar: ¿por qué un reintento no cobra dos veces?, ¿qué pasa si Pagos o la IA falla?, ¿dónde se controla el rol?, ¿cómo se evita una recompensa inventada?, ¿cómo recibe WS un cambio hecho por MCP?, ¿qué tres fechas mide el embudo? El [mapa de defensa](defensa.md) señala archivos y conceptos.
