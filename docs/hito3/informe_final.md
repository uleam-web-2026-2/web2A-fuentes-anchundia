# Informe de avance integrado · Hito 3 LealCafé

Fecha de revisión: 4 de diciembre de 2026, Ecuador. **La implementación local está integrada y verificada; la entrega académica completa todavía depende de publicación y evidencia real.**

Al cerrar la sesión se detuvieron los servicios temporales de auditoría, conservando volúmenes y respaldo. No queda el entorno de ensayo ocupando los puertos del proyecto. Registros: `.hito3-auditoria/detencion-ensayo.txt` y `detencion-postgres.txt`. Para iniciar el proyecto se siguen los pasos del README_HITO3.

## Materiales y contraste

Se analizaron los cinco PDF del docente (72 páginas), los tres ZIP de código por pasos y la misión del usuario. Se contrastaron los 15 criterios, desglosados en [73 comprobaciones](auditoria.md). [Trazabilidad](trazabilidad-parches.md) distingue la exigencia del docente de elecciones de implementación de Codex. No se atribuyen al profesor nombres de carpetas, archivos .patch o bibliotecas que no prescribe.

## Resultado implementado

- Se preservó el negocio de compras, puntos, canjes y el microservicio de Pagos, junto con todas sus pruebas originales. Se añadieron comprobaciones de regresión e integración.
- Dos reportes GraphQL administrativos, datos PostgreSQL, JWT/rol y límites AST de profundidad/complejidad; esquema, consultas de la hoja y pantallas correspondientes.
- Asistente de recompensas con interfaz Modelo, Gemini/Groq por entorno, salida validada contra catálogo, cálculo del servidor, timeout máximo de 4 s y cuota predeterminada de 10/h por cuenta.
- Cinco herramientas MCP oficiales, incluidas dos escrituras, en /mcp de la misma API y el mismo servicio/hub WS. Permisos de negocio compartidos; sin persistencia directa en herramientas.
- Frontera HTTP activa en paquete nuevo sin importar ORM/SQL. Se conservan los archivos antiguos; no se hizo una sustitución del proyecto del compañero.
- Embudo de origen, llegada, registro y primera conversión válida con cupón; migración adicional y permisos mínimos. Configuración de analítica preparada, todavía sin identificador real.
- Frontend con las clases y diseño existentes, perfil/sucursal, asistente y reportes; contrato canónico/HTML, documentación de despliegue, hoja, ocho decisiones, privacidad y workflow CI.
- Correcciones acotadas de aviso rechazado, consumo de mensajes inválidos y versiones de seguridad, con pruebas que conservan compatibilidad.

## Conservación y validación

El [registro de conservación](conservacion.md) lista los originales modificados y su autorización. El respaldo previo se verificó por SHA-256; no se eliminó ningún original ni se tocó una prueba recibida. No había .git y no se inventó historial.

Las [pruebas y seguridad](pruebas-y-seguridad.md) contienen cifras, herramientas, resultados y limitaciones. Hay PostgreSQL, API/Pagos y cliente reales en el entorno aislado; los proveedores IA del ensayo son simulados. Las vulnerabilidades alcanzables finales son cero; el análisis de backend conserva avisos no alcanzables en módulos requeridos. Ninguna prueba local se presenta como CI de GitHub o evidencia pública.

## Lo que falta para entregar al ingeniero

1. Vincular el repositorio real de la organización, registrar colaboración y declaración de Codex y ejecutar el workflow en GitHub. No se hizo push, commit, merge ni PR en esta carpeta.
2. Configurar credenciales y servicios reales Render/Neon y desplegar conforme a [la guía adaptada](../despliegue.md); aplicar la migración nueva sobre la base elegida solo con autorización. Completar las URLs reales en la hoja y verificar HTTPS, WSS, contrato, CORS, IP y roles desde fuera.
3. Probar Gemini y Groq con claves del servidor, activar Cloudflare y verificarlo antes de la publicación; configurar URL absoluta de la imagen OG. Probar la acción MCP desde un asistente en lenguaje natural con aviso visible.
4. Subir el guion antes de la primera prueba y evaluar cinco personas reales ajenas al curso: consentimiento, diez respuestas SUS, tiempos y observaciones. Corregir al menos tres problemas realmente observados y documentar commits/capturas antes/después. Las tablas permanecen vacías a propósito.
5. Publicar con autorización el enlace social con origen y reunir métricas/capturas de las tres fuentes en el mismo intervalo. No se inventaron usuarios ni conversiones.
6. Cuando se publique el pedido real anunciado para el 6 de diciembre a las 08:00, escribir y subir primero la predicción; después implementar en cambio-del-cliente y abrir el PR requerido para el 7 a las 23:59. No se adelantó un pedido todavía desconocido.

## Para correr y defender

Usar [README_HITO3](../../README_HITO3.md), que complementa el README y el ejecutable originales. La ampliación utiliza los tres Compose; el lanzador recibido corresponde al corte previo. Sin claves reales el asistente devuelve un error controlado y el resto del negocio sigue disponible.

Defensa breve: «Mantuvimos el servicio del compañero y agregamos transportes que reutilizan sus permisos. Pagos sigue separado y comunica por cola, con idempotencia. GraphQL solo consulta; la IA recomienda sobre catálogo validado sin mover puntos; MCP usa el mismo negocio y notifica por el mismo WebSocket. El embudo cuenta únicamente una conversión aprobada con cupón. Probamos fallos, roles y duplicados con datos ficticios, y separamos esos resultados de la evidencia humana y pública pendiente».

Preguntas para ensayar: ¿por qué un reintento no cobra dos veces?, ¿qué pasa si Pagos o la IA falla?, ¿dónde se controla el rol?, ¿cómo se evita una recompensa inventada?, ¿cómo recibe WS un cambio hecho por MCP?, ¿qué tres fechas mide el embudo? El [mapa de defensa](defensa.md) señala archivos y conceptos.
